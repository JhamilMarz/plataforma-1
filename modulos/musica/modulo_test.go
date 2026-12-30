package musica

import (
	"bytes"
	"image"
	"image/jpeg"
	"io"
	"slices"
	"strings"
	"testing"

	"plataforma/modulos/musica/dominio"
	"plataforma/modulos/musica/muestras"
	"plataforma/sdk"
	"plataforma/sdk/conformidad"
)

func TestConformidad(t *testing.T) { conformidad.Verificar(t, Nuevo()) }

type (
	biblioteca = dominio.Biblioteca
	cancion    = dominio.Cancion
	lista      = dominio.Lista
	seleccion  = dominio.Seleccion
)

// mp3 devuelve una canción válida. Cada marca da un contenido distinto.
func mp3(t *testing.T, marca byte) []byte {
	t.Helper()
	f, err := muestras.Audio(1)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	return append(b, marca)
}

func imagen(t *testing.T, lado int) []byte {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, lado, lado)), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func subir(t *testing.T, c conformidad.Cliente, marca byte) cancion {
	t.Helper()
	return conformidad.JSON[cancion](c.Pedir("POST", "/canciones?nombre=x.mp3", mp3(t, marca)).Exigir(201))
}

func leer(c conformidad.Cliente) biblioteca {
	return conformidad.JSON[biblioteca](c.Pedir("GET", "/", nil).Exigir(200))
}

func TestCicloDeUnaCancion(t *testing.T) {
	e := conformidad.Preparar(t, Nuevo())
	c := e.ClienteTotal(conformidad.EmpresaA)
	original := mp3(t, 1)

	x := subir(t, c, 1)
	if x.Titulo != "Amanecer en el altiplano" || x.Artista != "Viento Norte" || x.Album != "Pistas de prueba" || x.Pista != 1 || x.Anio != 2026 ||
		x.Kbps != 128 || x.DuracionMs < 25000 || x.DuracionMs > 27000 || x.Tamano != int64(len(original)) || x.Portada != nil {
		t.Fatalf("canción inesperada: %+v", x)
	}
	if r := c.Pedir("GET", "/canciones/"+x.ID+"/audio", nil).Exigir(200); !bytes.Equal(r.Cuerpo, original) {
		t.Error("el audio no llega idéntico a como se subió")
	}

	// La misma canción no se guarda dos veces, ni ocupa espacio.
	usado := e.EspacioUsado()
	c.Pedir("POST", "/canciones?nombre=copia.mp3", original).Exigir(409)
	c.Pedir("POST", "/canciones?nombre=falsa.mp3", []byte(strings.Repeat("no es música", 1000))).Exigir(400)
	if e.EspacioUsado() != usado {
		t.Error("una subida rechazada dejó su archivo")
	}

	portada := "/canciones/" + x.ID + "/portada"
	c.Pedir("POST", portada, []byte("<svg/>")).Exigir(400)
	c.Pedir("POST", portada, imagen(t, 1001)).Exigir(400)
	uno := conformidad.JSON[cancion](c.Pedir("POST", portada, imagen(t, 100)).Exigir(200))
	dos := conformidad.JSON[cancion](c.Pedir("POST", portada, imagen(t, 200)).Exigir(200))
	c.Pedir("GET", "/portadas/"+*uno.Portada, nil).Exigir(404)
	c.Pedir("GET", "/portadas/"+*dos.Portada, nil).Exigir(200)

	d := dominio.DatosCancion{Titulo: " Nuevo  título ", Artista: "Otra", Pista: 3}
	if y := conformidad.JSON[cancion](c.Pedir("PUT", "/canciones/"+x.ID, d).Exigir(200)); y.Titulo != "Nuevo título" || y.Album != "" || y.Portada == nil {
		t.Errorf("no se corrigió: %+v", y)
	}
	c.Pedir("PUT", "/canciones/"+x.ID, dominio.DatosCancion{Pista: -1}).Exigir(422)

	l := conformidad.JSON[lista](c.Pedir("POST", "/listas", dominio.DatosLista{Nombre: "Una"}).Exigir(201))
	c.Pedir("POST", "/listas/"+l.ID+"/canciones", seleccion{Canciones: []string{x.ID}}).Exigir(200)
	c.Pedir("PUT", "/canciones/"+x.ID+"/favorita", dominio.Marca{Favorita: true}).Exigir(204)
	c.Pedir("DELETE", "/canciones/"+x.ID, nil).Exigir(204)
	if b := leer(c); len(b.Canciones) != 0 || len(b.Listas) != 1 || len(b.Listas[0].Canciones) != 0 {
		t.Errorf("la canción eliminada sigue en algún lado: %+v", b)
	}
	if e.EspacioUsado() != 0 {
		t.Errorf("al eliminar quedaron %d bytes", e.EspacioUsado())
	}
	want := []string{"cancion.subida", "cancion.portada", "cancion.portada", "cancion.corregida", "lista.creada", "lista.modificada", "cancion.eliminada"}
	if got := e.Acciones(conformidad.EmpresaA); !slices.Equal(got, want) {
		t.Errorf("auditoría: %v, se esperaba %v", got, want)
	}
}

func TestListas(t *testing.T) {
	c := conformidad.Preparar(t, Nuevo()).ClienteTotal(conformidad.EmpresaA)
	a, b, x := subir(t, c, 1).ID, subir(t, c, 2).ID, subir(t, c, 3).ID
	c.Pedir("POST", "/listas", dominio.DatosLista{}).Exigir(422)
	l := conformidad.JSON[lista](c.Pedir("POST", "/listas", dominio.DatosLista{Nombre: "Viaje"}).Exigir(201))
	ruta := "/listas/" + l.ID + "/canciones"
	exigir := func(r conformidad.Respuesta, ids ...string) {
		t.Helper()
		if got := conformidad.JSON[lista](r.Exigir(200)); !slices.Equal(got.Canciones, ids) {
			t.Errorf("orden %v, se esperaba %v", got.Canciones, ids)
		}
	}
	const inexistente = "00000000-0000-7000-8000-000000000000"
	exigir(c.Pedir("POST", ruta, seleccion{Canciones: []string{b, a}}), b, a)
	exigir(c.Pedir("POST", ruta, seleccion{Canciones: []string{a, inexistente, x}}), b, a, x) // ni repetidas ni inexistentes
	exigir(c.Pedir("PUT", ruta, seleccion{Canciones: []string{x, b, x}}), x, b)
	exigir(c.Pedir("PUT", ruta, seleccion{Canciones: []string{}}))
	c.Pedir("PUT", ruta, seleccion{}).Exigir(400)
	c.Pedir("PUT", ruta, seleccion{Canciones: []string{"x"}}).Exigir(400)

	if got := conformidad.JSON[lista](c.Pedir("PUT", "/listas/"+l.ID, dominio.DatosLista{Nombre: "Viaje largo", Descripcion: "Sur"}).Exigir(200)); got.Nombre != "Viaje largo" || got.Descripcion != "Sur" {
		t.Errorf("no se cambió: %+v", got)
	}
	c.Pedir("DELETE", "/listas/"+l.ID, nil).Exigir(204)
	c.Pedir("DELETE", "/listas/"+l.ID, nil).Exigir(404)
	if n := len(leer(c).Canciones); n != 3 {
		t.Errorf("al borrar la lista quedaron %d canciones, se esperaban 3", n)
	}
}

// Todos escuchan el mismo catálogo, pero cada quien tiene lo suyo.
func TestLoPropioDeCadaPersona(t *testing.T) {
	e := conformidad.Preparar(t, Nuevo())
	ana := e.ClienteTotal(conformidad.EmpresaA)
	beto := e.Cliente(conformidad.EmpresaA, "musica.escuchar").Como("00000000-0000-7000-9000-000000000002")
	x := subir(t, ana, 1).ID
	l := conformidad.JSON[lista](ana.Pedir("POST", "/listas", dominio.DatosLista{Nombre: "De Ana"}).Exigir(201))
	ana.Pedir("PUT", "/canciones/"+x+"/favorita", dominio.Marca{Favorita: true}).Exigir(204)
	ana.Pedir("PUT", "/canciones/"+x+"/favorita", dominio.Marca{Favorita: true}).Exigir(204)
	for range 2 {
		ana.Pedir("POST", "/canciones/"+x+"/reproduccion", nil).Exigir(204)
	}
	if c := leer(ana).Canciones[0]; c.Favorita == nil || c.Veces != 2 || c.Ultima == nil {
		t.Errorf("no se guardó lo de Ana: %+v", c)
	}

	b := leer(beto)
	if len(b.Canciones) != 1 || b.Canciones[0].Favorita != nil || b.Canciones[0].Veces != 0 || len(b.Listas) != 0 {
		t.Errorf("Beto ve lo de Ana: %+v", b)
	}
	beto.Pedir("GET", "/canciones/"+x+"/audio", nil).Exigir(200)
	beto.Pedir("PUT", "/listas/"+l.ID, dominio.DatosLista{Nombre: "Mía"}).Exigir(404)
	beto.Pedir("POST", "/listas/"+l.ID+"/canciones", seleccion{Canciones: []string{x}}).Exigir(404)
	beto.Pedir("PUT", "/listas/"+l.ID+"/canciones", seleccion{Canciones: []string{}}).Exigir(404)
	beto.Pedir("DELETE", "/listas/"+l.ID, nil).Exigir(404)
	beto.Pedir("DELETE", "/canciones/"+x, nil).Exigir(403)

	ana.Pedir("PUT", "/canciones/"+x+"/favorita", dominio.Marca{}).Exigir(204)
	if leer(ana).Canciones[0].Favorita != nil {
		t.Error("no se quitó el me gusta")
	}
}

func TestOtraEmpresaNoEscuchaNiCambia(t *testing.T) {
	e := conformidad.Preparar(t, Nuevo())
	a, b := e.ClienteTotal(conformidad.EmpresaA), e.ClienteTotal(conformidad.EmpresaB)
	x := subir(t, a, 1).ID
	b.Pedir("GET", "/canciones/"+x+"/audio", nil).Exigir(404)
	b.Pedir("PUT", "/canciones/"+x, dominio.DatosCancion{Titulo: "Robada"}).Exigir(404)
	b.Pedir("POST", "/canciones/"+x+"/portada", imagen(t, 10)).Exigir(404)
	b.Pedir("PUT", "/canciones/"+x+"/favorita", dominio.Marca{Favorita: true}).Exigir(404)
	b.Pedir("POST", "/canciones/"+x+"/reproduccion", nil).Exigir(404)
	subir(t, b, 1) // el mismo mp3 sí puede estar en otra empresa
	a.Pedir("GET", "/canciones/"+x+"/audio", nil).Exigir(200)
}

func TestMuestrasSeEscuchanSinOcuparEspacio(t *testing.T) {
	e := conformidad.Preparar(t, Nuevo())
	if err := e.EnTx(conformidad.EmpresaA, func(tx sdk.Tx) error { return Nuevo().Ejemplos(tx) }); err != nil {
		t.Fatal(err)
	}
	c := e.ClienteTotal(conformidad.EmpresaA)
	for _, x := range leer(c).Canciones {
		c.Pedir("GET", "/canciones/"+x.ID+"/audio", nil).Exigir(200)
		c.Pedir("GET", "/portadas/"+*x.Portada, nil).Exigir(200)
	}
	if e.EspacioUsado() != 0 {
		t.Error("las muestras ocupan espacio")
	}
}
