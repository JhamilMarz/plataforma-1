package dominio

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// cuadros arma audio mudo MPEG 1 capa III a 44100 Hz. indice es la tasa: 14 es 320 kbps y 5, 64.
func cuadros(n int, indices ...byte) []byte {
	var b []byte
	for i := range n {
		c := []byte{0xFF, 0xFB, indices[i%len(indices)] << 4, 0}
		largo, _, _ := cuadro(c)
		b = append(b, append(c, make([]byte, largo-4)...)...)
	}
	return b
}

func v2(version, marcas byte, etiquetas ...string) []byte {
	cuerpo := strings.Join(etiquetas, "") + strings.Repeat("\x00", 20)
	n := len(cuerpo)
	return append([]byte{'I', 'D', '3', version, 0, marcas, 0, 0, byte(n >> 7), byte(n & 0x7F)}, cuerpo...)
}

func etiqueta(id, contenido string) string {
	return id + string([]byte{0, 0, 0, byte(len(contenido)), 0, 0}) + contenido
}

func TestLeerMP3(t *testing.T) {
	v1 := append([]byte("TAG"), make([]byte, 125)...)
	copy(v1[3:], "Antigua")
	copy(v1[33:], "Se\xf1ora")
	copy(v1[93:], "1987")
	v1[126], v1[127] = 4, 17
	unir := func(p ...[]byte) []byte { return bytes.Join(p, nil) }

	for nombre, c := range map[string]struct {
		datos    []byte
		kbps     int
		espera   DatosCancion
		cuadros  int
		invalido bool
	}{
		"calidad alta":  {datos: cuadros(100, 14), kbps: 320, cuadros: 100},
		"calidad baja":  {datos: cuadros(100, 5), kbps: 64, cuadros: 100},
		"tasa variable": {datos: cuadros(100, 5, 14), kbps: 192, cuadros: 100},
		"etiquetas 2.3": {datos: unir(v2(3, 0, etiqueta("TIT2", "\x01\xff\xfeN\x00i\x00\xf1\x00a\x00"), etiqueta("APIC", "\x00\x01\x02"), etiqueta("TPE1", "\x00Ana"), etiqueta("TRCK", "\x007/12"), etiqueta("TYER", "\x001999"), etiqueta("TCON", "\x00(17)")), cuadros(20, 14)),
			kbps: 320, cuadros: 20, espera: DatosCancion{Titulo: "Niña", Artista: "Ana", Pista: 7, Anio: 1999, Genero: "Rock"}},
		"etiquetas 2.4": {datos: unir(v2(4, 0, etiqueta("TPE1", "\x03Ana\x00Beto"), etiqueta("TDRC", "\x032020-05-01"), etiqueta("TCON", "\x03Cumbia")), cuadros(20, 14)),
			kbps: 320, cuadros: 20, espera: DatosCancion{Artista: "Ana, Beto", Anio: 2020, Genero: "Cumbia"}},
		"etiquetas 2.2":    {datos: unir(v2(2, 0, "TT2\x00\x00\x05\x00Hola"), cuadros(20, 14)), kbps: 320, cuadros: 20, espera: DatosCancion{Titulo: "Hola"}},
		"con relleno":      {datos: unir(v2(3, 0x80, etiqueta("TIT2", "\x01\xff\xfeA\x00")[:11]+"\xff\x00\xfeA\x00"), cuadros(20, 14)), kbps: 320, cuadros: 20, espera: DatosCancion{Titulo: "A"}},
		"etiquetas 1":      {datos: unir(cuadros(20, 14), v1), kbps: 320, cuadros: 20, espera: DatosCancion{Titulo: "Antigua", Artista: "Señora", Anio: 1987, Pista: 4, Genero: "Rock"}},
		"basura al inicio": {datos: unir([]byte("\xff\xfb\xe0basura"), cuadros(20, 14)), kbps: 320, cuadros: 20},
		"cortado":          {datos: cuadros(20, 14)[:20*1044-500], kbps: 313, cuadros: 20},
		"etiqueta enorme":  {datos: unir(v2(3, 0, "TIT2\xff\xff\xff\xff\x00\x00"), cuadros(20, 14)), kbps: 320, cuadros: 20},
		"vacío":            {datos: nil, invalido: true},
		"texto":            {datos: bytes.Repeat([]byte("esto no es música. "), 20000), invalido: true},
		"solo etiquetas":   {datos: v2(3, 0, etiqueta("TIT2", "\x00Hola")), invalido: true},
		"muy corto":        {datos: cuadros(3, 14), invalido: true},
	} {
		t.Run(nombre, func(t *testing.T) {
			a, err := LeerMP3(bytes.NewReader(c.datos))
			if c.invalido {
				if !errors.Is(err, ErrNoEsMP3) {
					t.Errorf("se aceptó: %+v, %v", a, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if a.Etiquetas != c.espera {
				t.Errorf("etiquetas: %+v, se esperaba %+v", a.Etiquetas, c.espera)
			}
			ms := c.cuadros * 1152 * 1000 / 44100
			if a.DuracionMs < ms-1 || a.DuracionMs > ms+1 || a.Kbps < c.kbps-1 || a.Kbps > c.kbps+1 {
				t.Errorf("%d ms a %d kbps, se esperaba %d ms a %d", a.DuracionMs, a.Kbps, ms, c.kbps)
			}
		})
	}
}

// Un archivo dañado nunca debe detener el servidor.
func FuzzLeerMP3(f *testing.F) {
	f.Add(append(v2(3, 0x80, etiqueta("TIT2", "\x01\xff\xfeA\x00")), cuadros(12, 14)...))
	f.Add(append(v2(4, 0x40, etiqueta("TCON", "\x03(17)")), cuadros(12, 5)...))
	f.Fuzz(func(t *testing.T, b []byte) { LeerMP3(bytes.NewReader(b)) })
}

func TestCompletarConElNombreDelArchivo(t *testing.T) {
	for archivo, espera := range map[string]DatosCancion{
		"Ana - Hola.mp3":                {Artista: "Ana", Titulo: "Hola"},
		"01 - Ana - Hola - En vivo.mp3": {Artista: "Ana", Titulo: "Hola - En vivo"},
		"02. - Hola.mp3":                {Titulo: "Hola"},
		"Hola.mp3":                      {Titulo: "Hola"},
		"":                              {Titulo: "Sin título"},
	} {
		if got := (DatosCancion{}).Completar(archivo); got != espera {
			t.Errorf("%q: %+v, se esperaba %+v", archivo, got, espera)
		}
	}
	d := DatosCancion{Titulo: " Con\x00 etiqueta ", Pista: -3}
	if got := d.Completar("Ana - Hola.mp3"); got.Titulo != "Con etiqueta" || got.Artista != "" || got.Pista != 0 {
		t.Errorf("la etiqueta debe ganar al nombre: %+v", got)
	}
}
