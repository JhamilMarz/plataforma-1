package anfitrion

import (
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"uuid"

	"plataforma/sdk"
)

// OpcionesNube son las de un depósito compatible con S3, como Cloudflare R2.
type OpcionesNube struct {
	URL       string // termina en el nombre del depósito
	Region    string // vacía es auto, la de Cloudflare
	ID, Clave string
	Carpeta   string // donde cada subida espera antes de salir
	Maximo    int64  // en bytes, entre todas las empresas
}

// Activa dice si se configuró alguna parte.
func (o OpcionesNube) Activa() bool { return o.URL != "" || o.ID != "" || o.Clave != "" }

// Revisar explica qué falta. Sin nada configurado, está bien.
func (o OpcionesNube) Revisar() error {
	if !o.Activa() {
		return nil
	}
	if o.URL == "" || o.ID == "" || o.Clave == "" {
		return errors.New("ARCHIVOS_S3_URL, ARCHIVOS_S3_ACCESS_KEY_ID y ARCHIVOS_S3_SECRET_ACCESS_KEY van juntas")
	}
	u, err := url.Parse(o.URL)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.RawQuery != "" ||
		strings.Count(strings.Trim(u.Path, "/"), "/") != 0 || strings.Trim(u.Path, "/") == "" {
		return errors.New("ARCHIVOS_S3_URL debe terminar en el nombre del depósito, como https://CUENTA.r2.cloudflarestorage.com/DEPOSITO")
	}
	return nil
}

// ErrNube es una respuesta inesperada del almacén.
type ErrNube struct {
	Operacion string
	Estado    int    // 0 si no se pudo conectar
	Codigo    string // el que da el servicio, por ejemplo AccessDenied
}

func (e *ErrNube) Error() string {
	if e.Estado == 0 {
		return "almacén de archivos: " + e.Operacion + ": no se pudo conectar: " + e.Codigo
	}
	return fmt.Sprintf("almacén de archivos: %s: %d %s", e.Operacion, e.Estado, e.Codigo)
}

const (
	limiteConsulta = 30 * time.Second // sin recibir nada
	limiteEnvio    = 10 * time.Minute
	// Quien sube un archivo suele leerlo enseguida, para revisarlo.
	duraReciente = time.Minute
)

// Nube guarda los archivos en un depósito compatible con S3. Todo pasa por este
// servidor, que comprueba los permisos: el depósito es privado.
type Nube struct {
	op     OpcionesNube
	log    *slog.Logger
	http   *http.Client
	espera string // carpeta de las subidas
	cuenta

	contando sync.Mutex
	contado  bool

	muRecientes sync.Mutex
	recientes   map[string]string // clave → archivo en espera
}

// NuevaNube cuenta lo que ya hay. Si el servicio no responde, solo lo avisa: lo
// demás debe seguir funcionando. Se vuelve a contar antes de guardar.
func NuevaNube(ctx context.Context, op OpcionesNube, log *slog.Logger) (*Nube, error) {
	if err := op.Revisar(); err != nil {
		return nil, err
	}
	op.URL, op.Region = strings.TrimRight(op.URL, "/"), cmp.Or(op.Region, "auto")
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.ResponseHeaderTimeout, t.DisableCompression = limiteConsulta, true
	n := &Nube{op: op, log: log, espera: filepath.Join(op.Carpeta, ".subidas"), recientes: map[string]string{},
		http: &http.Client{Transport: t, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	if err := os.MkdirAll(n.espera, 0o700); err != nil {
		return nil, err
	}
	// Quedan de un apagón. Una reciente puede ser de otro proceso.
	viejos, _ := os.ReadDir(n.espera)
	for _, v := range viejos {
		if i, err := v.Info(); err == nil && time.Since(i.ModTime()) > time.Hour {
			os.Remove(filepath.Join(n.espera, v.Name()))
		}
	}
	ctx, cancelar := context.WithTimeout(ctx, 10*time.Second)
	defer cancelar()
	if err := n.contar(ctx); err != nil {
		log.Error("el almacén de archivos no responde; lo demás funciona", "error", err.Error())
	}
	return n, nil
}

// contar suma lo que hay en el depósito, una sola vez.
func (n *Nube) contar(ctx context.Context) error {
	n.contando.Lock()
	defer n.contando.Unlock()
	if n.contado {
		return nil
	}
	var total cuenta
	for desde := ""; ; {
		q := url.Values{"list-type": {"2"}}
		if desde != "" {
			q.Set("continuation-token", desde)
		}
		resp, err := n.pedir(ctx, "contar", http.MethodGet, "", q, nil)
		if err != nil {
			return err
		}
		var l struct {
			Contents []struct {
				Key  string
				Size int64
			}
			IsTruncated           bool
			NextContinuationToken string
		}
		err = xml.NewDecoder(resp.Body).Decode(&l)
		resp.Body.Close()
		if err != nil {
			return fmt.Errorf("almacén de archivos: la lista no se entiende: %w", err)
		}
		for _, o := range l.Contents {
			total.sumar(o.Key, o.Size)
		}
		if desde = l.NextContinuationToken; !l.IsTruncated || desde == "" {
			break
		}
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.usado, n.por, n.contado = total.usado, total.por, true
	return nil
}

// Guardar recibe todo antes de enviarlo: una subida cortada nunca sale de aquí,
// y si el servicio falla un momento se puede repetir.
func (n *Nube) Guardar(ctx context.Context, clave string, r io.Reader) (int64, error) {
	if err := n.contar(ctx); err != nil {
		return 0, err
	}
	f, err := os.CreateTemp(n.espera, "*")
	if err != nil {
		return 0, err
	}
	quitar := func() { os.Remove(f.Name()) }
	huella := sha256.New()
	tamano, err := io.Copy(io.MultiWriter(f, huella), r)
	if err = errors.Join(err, f.Close()); err != nil {
		quitar()
		return 0, err
	}
	if n.sumar(clave, tamano) > n.op.Maximo {
		n.sumar(clave, -tamano)
		quitar()
		return 0, ErrSinEspacio
	}
	envio, cancelar := context.WithTimeout(ctx, limiteEnvio)
	defer cancelar()
	resp, err := n.pedir(envio, "guardar", http.MethodPut, clave, nil, &cuerpo{f.Name(), tamano, hex.EncodeToString(huella.Sum(nil))})
	if err != nil {
		quitar()
		n.sumar(clave, -tamano)
		// Pudo llegar aunque no se recibiera la respuesta.
		if resp, err := n.pedir(ctx, "borrar", http.MethodDelete, clave, nil, nil); err == nil {
			resp.Body.Close()
		}
		return 0, err
	}
	resp.Body.Close()
	n.muRecientes.Lock()
	n.recientes[clave] = f.Name()
	n.muRecientes.Unlock()
	time.AfterFunc(duraReciente, func() { n.olvidar(clave) })
	return tamano, nil
}

// olvidar quita la copia local de una subida.
func (n *Nube) olvidar(clave string) {
	n.muRecientes.Lock()
	defer n.muRecientes.Unlock()
	if nombre, ok := n.recientes[clave]; ok {
		os.Remove(nombre)
		delete(n.recientes, clave)
	}
}

// Abrir devuelve ErrNoEncontrado si no existe.
func (n *Nube) Abrir(ctx context.Context, clave string) (io.ReadSeekCloser, error) {
	n.muRecientes.Lock()
	nombre, ok := n.recientes[clave]
	n.muRecientes.Unlock()
	if ok {
		if f, err := os.Open(nombre); err == nil {
			return f, nil
		}
	}
	// Una canción tarda más en enviarse que el límite de una petición. La
	// lectura termina al cerrarla, o si el servicio deja de responder.
	l := &lectura{n: n, clave: clave, ctx: context.WithoutCancel(ctx)}
	if err := l.abrir(ctx, 0); err != nil {
		return nil, err
	}
	return l, nil
}

// Borrar no falla si el archivo ya no existe.
func (n *Nube) Borrar(ctx context.Context, clave string) error {
	ctx, cancelar := context.WithTimeout(ctx, limiteConsulta)
	defer cancelar()
	n.olvidar(clave)
	resp, err := n.pedir(ctx, "medir", http.MethodHead, clave, nil, nil)
	if e, ok := errors.AsType[*ErrNube](err); ok && e.Estado == http.StatusNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	tamano := resp.ContentLength
	resp.Body.Close()
	if resp, err = n.pedir(ctx, "borrar", http.MethodDelete, clave, nil, nil); err != nil {
		return err
	}
	resp.Body.Close()
	n.contando.Lock()
	defer n.contando.Unlock()
	if n.contado {
		n.sumar(clave, -tamano)
	}
	return nil
}

// Probar guarda, lee y borra un archivo, y devuelve cuánto ocupa lo que hay.
func (n *Nube) Probar(ctx context.Context) (int64, error) {
	clave := "prueba/prueba/" + uuid.NewV7().String()
	if _, err := n.Guardar(ctx, clave, strings.NewReader(clave)); err != nil {
		return 0, err
	}
	n.olvidar(clave) // para leerlo de la nube
	f, err := n.Abrir(ctx, clave)
	if err == nil {
		var b []byte
		b, err = io.ReadAll(f)
		f.Close()
		if err == nil && string(b) != clave {
			err = errors.New("el almacén de archivos devolvió otro contenido")
		}
	}
	err = errors.Join(err, n.Borrar(ctx, clave))
	return n.Total(), err
}

// lectura pide el archivo desde donde haga falta. Si la conexión se corta, por
// ejemplo porque el reproductor dejó de pedir un rato, sigue donde iba.
type lectura struct {
	n        *Nube
	clave    string
	ctx      context.Context
	cancelar context.CancelFunc
	cuerpo   io.ReadCloser // nil si hay que pedirlo
	va       int64         // por dónde va cuerpo
	pos      int64         // por dónde va quien lee
	tamano   int64
}

// abrir espera la respuesta mientras dure espera.
func (l *lectura) abrir(espera context.Context, desde int64) error {
	l.soltar()
	ctx, cancelar := context.WithCancel(l.ctx)
	parar := context.AfterFunc(espera, cancelar)
	resp, err := l.n.pedirDesde(ctx, l.clave, desde)
	parar()
	if e, ok := errors.AsType[*ErrNube](err); ok && e.Codigo == "NoSuchKey" {
		err = sdk.ErrNoEncontrado()
	}
	if err == nil && desde > 0 && resp.StatusCode != http.StatusPartialContent {
		resp.Body.Close()
		err = &ErrNube{"leer", resp.StatusCode, "sin lectura parcial"}
	}
	if err != nil {
		cancelar()
		return err
	}
	if desde == 0 {
		l.tamano = resp.ContentLength
	}
	l.cuerpo, l.cancelar, l.va = resp.Body, cancelar, desde
	return nil
}

func (l *lectura) soltar() {
	if l.cuerpo != nil {
		l.cancelar()
		l.cuerpo.Close()
		l.cuerpo = nil
	}
}

func (l *lectura) Read(b []byte) (int, error) {
	if l.pos >= l.tamano {
		return 0, io.EOF
	}
	var fallo error
	for range 2 {
		if l.cuerpo == nil || l.va != l.pos {
			if err := l.abrir(l.ctx, l.pos); err != nil {
				return 0, err
			}
		}
		reloj := time.AfterFunc(limiteConsulta, l.cancelar)
		leidos, err := l.cuerpo.Read(b)
		reloj.Stop()
		l.va += int64(leidos)
		l.pos += int64(leidos)
		if leidos > 0 || err == nil {
			return leidos, nil // si además falló, se verá en la próxima lectura
		}
		fallo = err
		l.soltar()
	}
	if fallo == io.EOF {
		fallo = io.ErrUnexpectedEOF
	}
	return 0, fallo
}

func (l *lectura) Seek(n int64, desde int) (int64, error) {
	switch desde {
	case io.SeekCurrent:
		n += l.pos
	case io.SeekEnd:
		n += l.tamano
	}
	if n < 0 {
		return 0, errors.New("posición negativa")
	}
	l.pos = n
	return n, nil
}

func (l *lectura) Close() error {
	l.soltar()
	return nil
}

// cuerpo es un archivo local por enviar.
type cuerpo struct {
	nombre string
	tamano int64
	huella string
}

func (n *Nube) pedir(ctx context.Context, operacion, metodo, clave string, q url.Values, c *cuerpo) (*http.Response, error) {
	return n.repetir(ctx, operacion, metodo, clave, q, "", c)
}

func (n *Nube) pedirDesde(ctx context.Context, clave string, desde int64) (*http.Response, error) {
	rango := ""
	if desde > 0 {
		rango = fmt.Sprintf("bytes=%d-", desde)
	}
	return n.repetir(ctx, "leer", http.MethodGet, clave, nil, rango, nil)
}

// repetir insiste si el servicio falla un momento. Todas las operaciones se
// pueden repetir sin cambiar el resultado.
func (n *Nube) repetir(ctx context.Context, operacion, metodo, clave string, q url.Values, rango string, c *cuerpo) (*http.Response, error) {
	var ultimo error
	for intento := range 3 {
		if intento > 0 {
			select {
			case <-ctx.Done():
				return nil, ultimo
			case <-time.After(time.Duration(intento) * 400 * time.Millisecond):
			}
		}
		resp, err := n.una(ctx, metodo, clave, q, rango, c)
		if err != nil {
			if u, ok := errors.AsType[*url.Error](err); ok {
				err = u.Err // sin la dirección
			}
			ultimo = &ErrNube{operacion, 0, err.Error()}
			continue
		}
		if resp.StatusCode < 300 {
			return resp, nil
		}
		var x struct{ Code string }
		xml.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&x)
		resp.Body.Close()
		ultimo = &ErrNube{operacion, resp.StatusCode, x.Code}
		if resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
			return nil, ultimo
		}
	}
	return nil, ultimo
}

func (n *Nube) una(ctx context.Context, metodo, clave string, q url.Values, rango string, c *cuerpo) (*http.Response, error) {
	direccion := n.op.URL
	if clave != "" {
		direccion += "/" + clave // ids y nombres de módulo: no hay nada que escapar
	}
	r, err := http.NewRequestWithContext(ctx, metodo, direccion, nil)
	if err != nil {
		return nil, err
	}
	r.URL.RawQuery = q.Encode()
	huella := huellaVacia
	if c != nil {
		f, err := os.Open(c.nombre)
		if err != nil {
			return nil, err
		}
		r.Body, r.ContentLength, huella = f, c.tamano, c.huella // lo cierra http
		if c.tamano == 0 {
			f.Close()
			r.Body = http.NoBody
		}
	}
	if rango != "" {
		r.Header.Set("Range", rango)
	}
	n.op.firmar(r, huella, time.Now())
	return n.http.Do(r)
}

// SHA-256 de nada.
const huellaVacia = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

// firmar aplica la firma versión 4 de AWS, la que usan los servicios
// compatibles con S3:
// https://docs.aws.amazon.com/AmazonS3/latest/API/sig-v4-header-based-auth.html
func (o OpcionesNube) firmar(r *http.Request, huella string, ahora time.Time) {
	momento := ahora.UTC().Format("20060102T150405Z")
	ambito := momento[:8] + "/" + o.Region + "/s3/aws4_request"
	r.Header.Set("X-Amz-Date", momento)
	r.Header.Set("X-Amz-Content-Sha256", huella)
	const firmadas = "host;x-amz-content-sha256;x-amz-date"
	camino := cmp.Or(r.URL.EscapedPath(), "/")
	pedido := strings.Join([]string{r.Method, camino, strings.ReplaceAll(r.URL.RawQuery, "+", "%20"),
		"host:" + r.URL.Host, "x-amz-content-sha256:" + huella, "x-amz-date:" + momento, "", firmadas, huella}, "\n")
	suma := sha256.Sum256([]byte(pedido))
	texto := "AWS4-HMAC-SHA256\n" + momento + "\n" + ambito + "\n" + hex.EncodeToString(suma[:])
	clave := []byte("AWS4" + o.Clave)
	for _, parte := range []string{momento[:8], o.Region, "s3", "aws4_request", texto} {
		h := hmac.New(sha256.New, clave)
		h.Write([]byte(parte))
		clave = h.Sum(nil)
	}
	r.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+o.ID+"/"+ambito+", SignedHeaders="+firmadas+", Signature="+hex.EncodeToString(clave))
}
