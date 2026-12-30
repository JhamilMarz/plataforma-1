package conformidad

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

// guarda es un módulo que recibe, entrega y borra archivos.
func guarda() falso {
	const p = "falso.ver"
	return falso{sql: tablaBuena, rutas: func(r sdk.Router) {
		r.Post("/", p, func(c *sdk.Ctx) error {
			a, err := c.RecibirArchivo(1000)
			if err != nil {
				return err
			}
			if c.Consulta("falla") != "" {
				return sdk.ErrConflicto("No.")
			}
			if c.Consulta("panico") != "" {
				panic("x")
			}
			return c.JSON(201, a)
		})
		r.Get("/{id}", p, func(c *sdk.Ctx) error {
			return c.EnviarArchivo(c.Param("id"), sdk.Envio{Tipo: "text/plain", Recordar: time.Hour})
		})
		r.Delete("/{id}", p, func(c *sdk.Ctx) error {
			if err := c.BorrarArchivo(c.Param("id")); err != nil {
				return err
			}
			if c.Consulta("falla") != "" {
				return sdk.ErrConflicto("No.")
			}
			return c.Vacio()
		})
	}}
}

// enLosDos prueba lo mismo con los archivos en el disco y en la nube.
func enLosDos(t *testing.T, f func(*testing.T, *Entorno)) {
	t.Run("disco", func(t *testing.T) { f(t, Preparar(t, guarda())) })
	t.Run("nube", func(t *testing.T) {
		e := Preparar(t, guarda())
		e.montar(nuevaNube(t, nuevoDeposito(t), 1<<30))
		f(t, e)
	})
}

func TestArchivos(t *testing.T) { enLosDos(t, probarArchivos) }

func probarArchivos(t *testing.T, e *Entorno) {
	a, b := e.ClienteTotal(EmpresaA), e.ClienteTotal(EmpresaB)
	x := JSON[sdk.Archivo](a.Pedir("POST", "/", []byte("hola")).Exigir(201))
	if x.Tamano != 4 || len(x.Huella) != 64 || e.EspacioUsado() != 4 {
		t.Fatalf("archivo inesperado: %+v, %d bytes usados", x, e.EspacioUsado())
	}
	if r := a.Pedir("GET", "/"+x.ID, nil).Exigir(200); string(r.Cuerpo) != "hola" {
		t.Errorf("se recibió %q", r.Cuerpo)
	}
	b.Pedir("GET", "/"+x.ID, nil).Exigir(404)
	b.Pedir("DELETE", "/"+x.ID, nil).Exigir(204) // no encuentra nada que borrar
	a.Pedir("GET", "/no-es-un-id", nil).Exigir(404)

	// Si el handler falla, no se guarda lo recibido ni se borra lo que había.
	a.Pedir("POST", "/?falla=1", []byte("otro")).Exigir(409)
	a.Pedir("POST", "/?panico=1", []byte("otro")).Exigir(500)
	a.Pedir("POST", "/", make([]byte, 1001)).Exigir(413)
	a.Pedir("POST", "/", nil).Exigir(400)
	a.Pedir("DELETE", "/"+x.ID+"?falla=1", nil).Exigir(409)
	if e.EspacioUsado() != 4 {
		t.Errorf("quedaron archivos sueltos: %d bytes", e.EspacioUsado())
	}

	// El espacio del plan cuenta solo lo de esta empresa.
	b.Pedir("POST", "/", []byte("muchos bytes")).Exigir(201)
	tope := int64(10)
	a.acceso.Topes.Espacio = &tope
	if r := a.Pedir("POST", "/", []byte("1234567")).Exigir(409); !strings.Contains(string(r.Cuerpo), "limite_plan") {
		t.Errorf("respuesta inesperada: %s", r.Cuerpo)
	}
	y := JSON[sdk.Archivo](a.Pedir("POST", "/", []byte("123456")).Exigir(201))
	a.Pedir("DELETE", "/"+y.ID, nil).Exigir(204)

	a.Pedir("DELETE", "/"+x.ID, nil).Exigir(204)
	a.Pedir("GET", "/"+x.ID, nil).Exigir(404)
	if e.EspacioUsado() != 12 { // queda el de la otra empresa
		t.Errorf("no se liberó el espacio: %d bytes", e.EspacioUsado())
	}
}

func TestArchivoPorPartesYSubidaCortada(t *testing.T) { enLosDos(t, probarPartes) }

func probarPartes(t *testing.T, e *Entorno) {
	a := e.ClienteTotal(EmpresaA)
	x := JSON[sdk.Archivo](a.Pedir("POST", "/", []byte("0123456789")).Exigir(201))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		e.servidor.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claveAcceso{}, *a.acceso)))
	}))
	defer srv.Close()
	base := srv.URL + "/api/t/empresa-a/m/falso/"

	r, _ := http.NewRequest("GET", base+x.ID, nil)
	r.Header.Set("Range", "bytes=3-5")
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	cuerpo, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 206 || string(cuerpo) != "345" || resp.Header.Get("Content-Type") != "text/plain" ||
		resp.Header.Get("Cache-Control") != "private, max-age=3600" || !strings.Contains(resp.Header.Get("Content-Security-Policy"), "sandbox") {
		t.Errorf("respuesta parcial inesperada: %d %q %v", resp.StatusCode, cuerpo, resp.Header)
	}

	// La conexión se corta a la mitad: no debe quedar nada.
	entrada, salida := io.Pipe()
	r, _ = http.NewRequest("POST", base, entrada)
	r.ContentLength = 100
	go func() {
		salida.Write([]byte("a medias"))
		salida.CloseWithError(errors.New("sin internet"))
	}()
	if resp, err := http.DefaultClient.Do(r); err == nil {
		resp.Body.Close()
	}
	for range 100 {
		if e.EspacioUsado() == 10 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if e.EspacioUsado() != 10 {
		t.Errorf("la subida cortada dejó %d bytes", e.EspacioUsado()-10)
	}
}

func TestDiscoRespetaSuTope(t *testing.T) {
	carpeta := t.TempDir()
	d, err := anfitrion.NuevoDisco(carpeta, 10)
	if err != nil {
		t.Fatal(err)
	}
	guardar := func(clave string, n int) error {
		_, err := d.Guardar(t.Context(), clave, bytes.NewReader(make([]byte, n)))
		return err
	}
	if err := guardar("e/m/uno", 6); err != nil {
		t.Fatal(err)
	}
	if err := guardar("e/m/dos", 5); !errors.Is(err, anfitrion.ErrSinEspacio) || d.Total() != 6 {
		t.Errorf("pasó el tope: %v, %d bytes", err, d.Total())
	}
	if guardar("../afuera", 1) == nil {
		t.Error("escribió fuera de su carpeta")
	}
	// Al volver a abrir cuenta lo que hay y quita lo que dejó un apagón.
	viejo := filepath.Join(carpeta, "e", "m", "tres.parcial")
	if err := os.WriteFile(viejo, []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	antes := time.Now().Add(-2 * time.Hour)
	os.Chtimes(viejo, antes, antes)
	if d, err = anfitrion.NuevoDisco(carpeta, 10); err != nil || d.Total() != 6 {
		t.Errorf("al reabrir: %v, %d bytes", err, d.Total())
	}
	if _, err := os.Stat(viejo); err == nil {
		t.Error("no se quitó la subida a medias")
	}
}
