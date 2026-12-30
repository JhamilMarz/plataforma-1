package conformidad

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

// deposito imita lo que la plataforma usa de un servicio compatible con S3.
type deposito struct {
	t        *testing.T
	url      string
	mu       sync.Mutex
	objetos  map[string][]byte
	pedidos  []string
	fallar   int  // cuántas respuestas 503 dar
	negar    bool // clave equivocada
	cortarEn int  // corta cada lectura tras estos bytes
}

func nuevoDeposito(t *testing.T) *deposito {
	d := &deposito{t: t, objetos: map[string][]byte{}}
	srv := httptest.NewServer(d)
	t.Cleanup(srv.Close)
	d.url = srv.URL + "/archivos"
	return d
}

func (d *deposito) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	cuerpo, _ := io.ReadAll(r.Body)
	d.mu.Lock()
	defer d.mu.Unlock()
	clave := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/archivos"), "/")
	d.pedidos = append(d.pedidos, r.Method+" "+r.Header.Get("Range"))
	responder := func(estado int, codigo string) {
		w.WriteHeader(estado)
		io.WriteString(w, "<Error><Code>"+codigo+"</Code></Error>")
	}
	if d.fallar > 0 {
		d.fallar--
		responder(503, "SlowDown")
		return
	}
	suma := sha256.Sum256(cuerpo)
	if d.negar || !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=id/") ||
		r.Header.Get("X-Amz-Content-Sha256") != hex.EncodeToString(suma[:]) {
		responder(403, "AccessDenied")
		return
	}
	datos, hay := d.objetos[clave]
	switch {
	case r.Method == "PUT":
		d.objetos[clave] = cuerpo
	case r.Method == "DELETE":
		delete(d.objetos, clave)
		w.WriteHeader(204)
	case clave == "": // de a dos por página
		type objeto struct {
			Key  string
			Size int
		}
		l := struct {
			XMLName               xml.Name `xml:"ListBucketResult"`
			Contents              []objeto
			IsTruncated           bool
			NextContinuationToken string
		}{}
		for _, k := range slices.Sorted(maps.Keys(d.objetos)) {
			if k <= r.URL.Query().Get("continuation-token") {
				continue
			}
			if len(l.Contents) == 2 {
				l.IsTruncated, l.NextContinuationToken = true, l.Contents[1].Key
				break
			}
			l.Contents = append(l.Contents, objeto{k, len(d.objetos[k])})
		}
		xml.NewEncoder(w).Encode(l)
	case !hay:
		responder(404, "NoSuchKey")
	default:
		if d.cortarEn > 0 && r.Method == "GET" {
			w = &cortado{w, d.cortarEn}
		}
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(datos))
	}
}

type cortado struct {
	http.ResponseWriter
	quedan int
}

func (c *cortado) Write(b []byte) (int, error) {
	if len(b) > c.quedan {
		c.ResponseWriter.Write(b[:c.quedan])
		http.NewResponseController(c.ResponseWriter).Flush()
		panic(http.ErrAbortHandler)
	}
	c.quedan -= len(b)
	return c.ResponseWriter.Write(b)
}

func nuevaNube(t *testing.T, d *deposito, maximo int64) *anfitrion.Nube {
	t.Helper()
	n, err := anfitrion.NuevaNube(t.Context(), anfitrion.OpcionesNube{URL: d.url, ID: "id", Clave: "x", Carpeta: t.TempDir(), Maximo: maximo},
		slog.New(slog.NewTextHandler(t.Output(), nil)))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestNubeCuentaRespetaSuTopeYReintenta(t *testing.T) {
	d := nuevoDeposito(t)
	for _, k := range []string{"a/m/1", "a/m/2", "a/m/3", "b/m/4", "b/m/5"} {
		d.objetos[k] = []byte("12")
	}
	n := nuevaNube(t, d, 15)
	if n.Total() != 10 || n.Usado("a") != 6 || n.Usado("b") != 4 {
		t.Fatalf("contó %d, %d y %d", n.Total(), n.Usado("a"), n.Usado("b"))
	}
	if _, err := n.Guardar(t.Context(), "a/m/6", strings.NewReader("123456")); !errors.Is(err, anfitrion.ErrSinEspacio) || n.Total() != 10 {
		t.Errorf("pasó el tope: %v, %d bytes", err, n.Total())
	}
	d.fallar = 2
	if _, err := n.Guardar(t.Context(), "a/m/6", strings.NewReader("12345")); err != nil || string(d.objetos["a/m/6"]) != "12345" {
		t.Errorf("no insistió: %v", err)
	}
	if err := n.Borrar(t.Context(), "a/m/6"); err != nil || n.Total() != 10 {
		t.Errorf("al borrar: %v, %d bytes", err, n.Total())
	}
	if err := n.Borrar(t.Context(), "a/m/6"); err != nil || n.Total() != 10 {
		t.Errorf("al borrar otra vez: %v, %d bytes", err, n.Total())
	}
}

func TestNubeSigueSiSeCortaLaLectura(t *testing.T) {
	d := nuevoDeposito(t)
	datos := bytes.Repeat([]byte("0123456789"), 5000)
	d.objetos["a/m/1"], d.cortarEn = datos, 20_000
	n := nuevaNube(t, d, 1<<20)
	f, err := n.Abrir(t.Context(), "a/m/1")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if b, err := io.ReadAll(f); err != nil || !bytes.Equal(b, datos) {
		t.Errorf("se leyeron %d bytes: %v", len(b), err)
	}
	if _, err := n.Abrir(t.Context(), "a/m/2"); err == nil || err.(*sdk.Error).Estado != 404 {
		t.Errorf("uno que no existe: %v", err)
	}
}

// Lo recién subido se revisa sin volver a descargarlo, y no queda en el disco.
func TestNubeLeeLoRecienteDelServidor(t *testing.T) {
	d := nuevoDeposito(t)
	carpeta := t.TempDir()
	n, err := anfitrion.NuevaNube(t.Context(), anfitrion.OpcionesNube{URL: d.url, ID: "id", Clave: "x", Carpeta: carpeta, Maximo: 100}, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := n.Guardar(t.Context(), "a/m/1", strings.NewReader("hola")); err != nil {
		t.Fatal(err)
	}
	antes := len(d.pedidos)
	f, err := n.Abrir(t.Context(), "a/m/1")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(f)
	f.Close()
	if string(b) != "hola" || len(d.pedidos) != antes {
		t.Errorf("leyó %q con %d pedidos", b, len(d.pedidos)-antes)
	}
	n.Borrar(t.Context(), "a/m/1")
	if quedan, _ := os.ReadDir(filepath.Join(carpeta, ".subidas")); len(quedan) != 0 {
		t.Errorf("quedaron %d copias", len(quedan))
	}
	if u, err := n.Probar(t.Context()); err != nil || u != 0 || len(d.objetos) != 0 {
		t.Errorf("la prueba falló o dejó algo: %v, %d", err, len(d.objetos))
	}
}

// Sin el servicio, la plataforma arranca, no guarda, y se recupera sola.
func TestNubeCaidaNoDetieneLoDemas(t *testing.T) {
	d := nuevoDeposito(t)
	d.objetos["a/m/1"], d.negar = []byte("12"), true
	n := nuevaNube(t, d, 100)
	_, err := n.Guardar(t.Context(), "a/m/2", strings.NewReader("x"))
	if e, ok := errors.AsType[*anfitrion.ErrNube](err); !ok || e.Codigo != "AccessDenied" {
		t.Errorf("error inesperado: %v", err)
	}
	d.mu.Lock()
	d.negar = false
	d.mu.Unlock()
	if _, err := n.Guardar(t.Context(), "a/m/2", strings.NewReader("x")); err != nil || n.Total() != 3 {
		t.Errorf("no se recuperó: %v, %d bytes", err, n.Total())
	}
}

func TestOpcionesDeLaNube(t *testing.T) {
	for _, u := range []string{"", "https://x.test", "https://x.test/", "x.test/a", "https://x.test/a/b", "ftp://x.test/a"} {
		if (anfitrion.OpcionesNube{URL: u, ID: "id", Clave: "x"}).Revisar() == nil {
			t.Errorf("aceptó %q", u)
		}
	}
	if err := (anfitrion.OpcionesNube{URL: "https://x.test/a/", ID: "id", Clave: "x"}).Revisar(); err != nil {
		t.Error(err)
	}
	if (anfitrion.OpcionesNube{URL: "https://x.test/a"}).Revisar() == nil {
		t.Error("aceptó una dirección sin claves")
	}
}
