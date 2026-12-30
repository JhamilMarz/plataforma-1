package dominio

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode/utf16"
)

// ErrNoEsMP3 indica que el archivo no es audio MP3 o está dañado.
var ErrNoEsMP3 = errors.New("no es un mp3")

// Audio es lo que se averigua al leer un mp3.
type Audio struct {
	DuracionMs int          `json:"-"`
	Kbps       int          `json:"-"`
	Etiquetas  DatosCancion `json:"-"`
}

// LeerMP3 recorre el archivo cuadro por cuadro. Así la duración es exacta aun
// con tasa variable, y se rechaza lo que solo tiene la extensión .mp3. Usa poca
// memoria sin importar el tamaño.
func LeerMP3(f io.ReadSeeker) (Audio, error) {
	var a Audio
	inicio, err := leerID3v2(f, &a.Etiquetas)
	if err != nil {
		return a, err
	}
	if _, err := f.Seek(inicio, io.SeekStart); err != nil {
		return a, err
	}
	cuadros, bytesAudio, segundos, err := recorrer(bufio.NewReaderSize(f, 64<<10))
	if err != nil {
		return a, err
	}
	if cuadros < 10 {
		return a, ErrNoEsMP3
	}
	a.DuracionMs = int(segundos*1000 + 0.5)
	a.Kbps = int(float64(bytesAudio)*8/segundos/1000 + 0.5)
	return a, leerID3v1(f, &a.Etiquetas)
}

var tasas = map[bool][16]int{ // en kbps; true es MPEG 1
	true:  {0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320, 0},
	false: {0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160, 0},
}

// cuadro interpreta los 4 bytes que encabezan cada cuadro de audio.
func cuadro(b []byte) (largo int, segundos float64, ok bool) {
	if b[0] != 0xFF || b[1]&0xE0 != 0xE0 {
		return 0, 0, false
	}
	version, capa := b[1]>>3&3, b[1]>>1&3 // version 3 es MPEG 1; 2, MPEG 2; 0, MPEG 2.5
	kbps, frecuencia := tasas[version == 3][b[2]>>4], b[2]>>2&3
	if version == 1 || capa != 1 || kbps == 0 || frecuencia == 3 {
		return 0, 0, false
	}
	hz := []int{44100, 48000, 32000}[frecuencia]
	muestras := 1152
	switch version {
	case 2:
		hz, muestras = hz/2, 576
	case 0:
		hz, muestras = hz/4, 576
	}
	return muestras/8*kbps*1000/hz + int(b[2]>>1&1), float64(muestras) / float64(hz), true
}

// Bytes ajenos al audio que se toleran en todo el archivo.
const basura = 128 << 10

func recorrer(r *bufio.Reader) (cuadros int, total int64, segundos float64, err error) {
	saltados := 0
	for {
		b, err := r.Peek(4)
		if err == io.EOF {
			return cuadros, total, segundos, nil
		}
		if err != nil {
			return 0, 0, 0, err
		}
		largo, s, ok := cuadro(b)
		if ok && cuadros == 0 {
			// Para empezar, el siguiente también debe ser un cuadro: evita
			// confundir datos cualquiera con audio.
			if sig, _ := r.Peek(largo + 4); len(sig) == largo+4 {
				_, _, ok = cuadro(sig[largo:])
			}
		}
		if !ok {
			if string(b[:3]) == "TAG" || string(b) == "APET" { // etiquetas al final
				return cuadros, total, segundos, nil
			}
			if saltados++; saltados > basura {
				if cuadros == 0 {
					return 0, 0, 0, ErrNoEsMP3
				}
				return cuadros, total, segundos, nil
			}
			r.Discard(1)
			continue
		}
		n, err := r.Discard(largo)
		if err != nil && err != io.EOF {
			return 0, 0, 0, err
		}
		cuadros, total, segundos = cuadros+1, total+int64(n), segundos+s
	}
}

func syncsafe(b []byte) int64 {
	return int64(b[0]&0x7F)<<21 | int64(b[1]&0x7F)<<14 | int64(b[2]&0x7F)<<7 | int64(b[3]&0x7F)
}

// leerID3v2 lee las etiquetas del comienzo y devuelve dónde empieza el audio.
// Las que no entiende se saltan: no impiden escuchar la canción.
func leerID3v2(f io.ReadSeeker, d *DatosCancion) (int64, error) {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return 0, err
	}
	cab := make([]byte, 10)
	if _, err := io.ReadFull(f, cab); err == io.EOF || err == io.ErrUnexpectedEOF {
		return 0, ErrNoEsMP3
	} else if err != nil {
		return 0, err
	}
	if string(cab[:3]) != "ID3" {
		return 0, nil
	}
	version, marcas, largo := cab[3], cab[5], syncsafe(cab[6:])
	fin := 10 + largo
	if marcas&0x10 != 0 {
		fin += 10 // repite la cabecera al final
	}
	if version < 2 || version > 4 {
		return fin, nil
	}
	var r io.Reader = bufio.NewReader(io.LimitReader(f, largo))
	if marcas&0x80 != 0 && version < 4 {
		r = &sinRelleno{r: bufio.NewReader(io.LimitReader(f, largo))}
	}
	if marcas&0x40 != 0 && version > 2 { // cabecera extendida
		b := make([]byte, 4)
		if _, err := io.ReadFull(r, b); err != nil {
			return fin, nil
		}
		n := int64(binary.BigEndian.Uint32(b))
		if version == 4 {
			n = syncsafe(b) - 4
		}
		if _, err := io.CopyN(io.Discard, r, max(n, 0)); err != nil {
			return fin, nil
		}
	}
	leerEtiquetas(r, version, d)
	return fin, nil
}

func leerEtiquetas(r io.Reader, version byte, d *DatosCancion) {
	anchoCab, anchoID := 10, 4
	if version == 2 {
		anchoCab, anchoID = 6, 3
	}
	cab := make([]byte, anchoCab)
	for {
		if _, err := io.ReadFull(r, cab); err != nil || cab[0] == 0 {
			return
		}
		var n int64
		var marcas byte
		switch version {
		case 2:
			n = int64(cab[3])<<16 | int64(cab[4])<<8 | int64(cab[5])
		case 3:
			n = int64(binary.BigEndian.Uint32(cab[4:]))
			if cab[9]&0xC0 != 0 { // comprimida o cifrada
				marcas = 0x0C
			}
		case 4:
			n, marcas = syncsafe(cab[4:]), cab[9]
		}
		destino := campo(string(cab[:anchoID]), d)
		if destino == nil || n > 16<<10 || marcas&0x0C != 0 {
			if _, err := io.CopyN(io.Discard, r, n); err != nil {
				return
			}
			continue
		}
		b := make([]byte, n)
		if _, err := io.ReadFull(r, b); err != nil {
			return
		}
		if marcas&0x01 != 0 && len(b) >= 4 { // largo repetido
			b = b[4:]
		}
		if marcas&0x02 != 0 {
			b, _ = io.ReadAll(&sinRelleno{r: bufio.NewReader(bytes.NewReader(b))})
		}
		destino(texto(b))
	}
}

// campo dice qué hacer con cada etiqueta. nil es que no interesa.
func campo(id string, d *DatosCancion) func(string) {
	poner := func(p *string) func(string) { return func(s string) { *p = s } }
	numero := func(p *int, digitos int) func(string) {
		return func(s string) { *p = primerNumero(s, digitos) }
	}
	switch id {
	case "TIT2", "TT2":
		return poner(&d.Titulo)
	case "TPE1", "TP1":
		return poner(&d.Artista)
	case "TPE2", "TP2":
		return poner(&d.ArtistaAlbum)
	case "TALB", "TAL":
		return poner(&d.Album)
	case "TRCK", "TRK":
		return numero(&d.Pista, 3)
	case "TYER", "TYE", "TDRC":
		return numero(&d.Anio, 4)
	case "TCON", "TCO":
		return func(s string) { d.Genero = genero(s) }
	}
	return nil
}

// primerNumero lee "7" de "7/12" y "1999" de "1999-05-01".
func primerNumero(s string, digitos int) int {
	s = strings.TrimSpace(s)
	i := 0
	for i < len(s) && i < digitos && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	n, _ := strconv.Atoi(s[:i])
	return n
}

// texto decodifica una etiqueta. Varios valores se unen con coma.
func texto(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	codigo, b := b[0], b[1:]
	var s string
	switch codigo {
	case 0:
		s = latin1(b)
	case 1, 2:
		var orden binary.ByteOrder = binary.BigEndian
		if codigo == 1 {
			orden = binary.LittleEndian
		}
		if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
			orden, b = binary.LittleEndian, b[2:]
		} else if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
			orden, b = binary.BigEndian, b[2:]
		}
		u := make([]uint16, len(b)/2)
		for i := range u {
			u[i] = orden.Uint16(b[2*i:])
		}
		s = strings.ReplaceAll(string(utf16.Decode(u)), "\ufeff", "")
	case 3:
		s = string(b)
	}
	partes := strings.FieldsFunc(s, func(r rune) bool { return r == 0 })
	return strings.Join(partes, ", ")
}

func latin1(b []byte) string {
	r := make([]rune, len(b))
	for i, c := range b {
		r[i] = rune(c)
	}
	return string(r)
}

// leerID3v1 completa lo que falte con los 128 bytes finales, el formato antiguo.
func leerID3v1(f io.ReadSeeker, d *DatosCancion) error {
	if _, err := f.Seek(-128, io.SeekEnd); err != nil {
		return nil // más corto que la etiqueta
	}
	b := make([]byte, 128)
	if _, err := io.ReadFull(f, b); err != nil {
		return err
	}
	if string(b[:3]) != "TAG" {
		return nil
	}
	poner := func(p *string, b []byte) {
		if *p == "" {
			b, _, _ = bytes.Cut(b, []byte{0})
			*p = strings.TrimSpace(latin1(b))
		}
	}
	poner(&d.Titulo, b[3:33])
	poner(&d.Artista, b[33:63])
	poner(&d.Album, b[63:93])
	if d.Anio == 0 {
		d.Anio = primerNumero(string(b[93:97]), 4)
	}
	if d.Pista == 0 && b[125] == 0 {
		d.Pista = int(b[126])
	}
	if d.Genero == "" && int(b[127]) < len(generos) {
		d.Genero = generos[b[127]]
	}
	return nil
}

// sinRelleno quita los ceros que algunas etiquetas agregan después de 0xFF.
type sinRelleno struct {
	r  *bufio.Reader
	ff bool
}

func (s *sinRelleno) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		b, err := s.r.ReadByte()
		if err != nil {
			if n > 0 {
				return n, nil
			}
			return 0, err
		}
		if s.ff && b == 0 {
			s.ff = false
			continue
		}
		s.ff = b == 0xFF
		p[n] = b
		n++
	}
	return n, nil
}

// genero traduce los códigos antiguos: "(17)" y "17" son Rock.
func genero(s string) string {
	s = strings.TrimSpace(s)
	numero := s
	if dentro, resto, ok := strings.Cut(strings.TrimPrefix(s, "("), ")"); ok && strings.HasPrefix(s, "(") {
		if resto != "" {
			return strings.TrimSpace(resto)
		}
		numero = dentro
	}
	if n, err := strconv.Atoi(numero); err == nil {
		if n >= 0 && n < len(generos) {
			return generos[n]
		}
		return ""
	}
	return s
}

var generos = strings.Split("Blues|Classic Rock|Country|Dance|Disco|Funk|Grunge|Hip-Hop|Jazz|Metal|New Age|Oldies|Other|Pop|R&B|Rap|Reggae|Rock|Techno|Industrial|Alternative|Ska|Death Metal|Pranks|Soundtrack|Euro-Techno|Ambient|Trip-Hop|Vocal|Jazz+Funk|Fusion|Trance|Classical|Instrumental|Acid|House|Game|Sound Clip|Gospel|Noise|Alternative Rock|Bass|Soul|Punk|Space|Meditative|Instrumental Pop|Instrumental Rock|Ethnic|Gothic|Darkwave|Techno-Industrial|Electronic|Pop-Folk|Eurodance|Dream|Southern Rock|Comedy|Cult|Gangsta|Top 40|Christian Rap|Pop/Funk|Jungle|Native American|Cabaret|New Wave|Psychedelic|Rave|Showtunes|Trailer|Lo-Fi|Tribal|Acid Punk|Acid Jazz|Polka|Retro|Musical|Rock & Roll|Hard Rock", "|")
