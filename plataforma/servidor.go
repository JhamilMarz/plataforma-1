package plataforma

import (
	"context"
	"embed"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

//go:embed migraciones/*.sql
var migraciones embed.FS

// Migrar deja la base al día.
func Migrar(ctx context.Context, url string, modulos ...sdk.Modulo) error {
	return anfitrion.MigrarCon(ctx, url, []anfitrion.Esquema{{Nombre: "plataforma", Archivos: migraciones}}, modulos...)
}

// Preparar aplica las migraciones y configura el proveedor de
// identidad. Se ejecuta en cada
// despliegue, antes de arrancar. Es lo único que usa las claves de
// administración.
func Preparar(ctx context.Context, c Config, modulos ...sdk.Modulo) error {
	if c.MigradorURL == "" {
		return errors.New("preparar necesita BD_MIGRADOR_URL")
	}
	if err := Migrar(ctx, c.MigradorURL, modulos...); err != nil {
		return err
	}
	return c.prepararIdentidad(ctx)
}

// Plataforma atiende todas las peticiones.
type Plataforma struct {
	cfg         Config
	bd          *pgxpool.Pool
	log         *slog.Logger
	fallos      anfitrion.Fallos
	cuentas     cuentas
	ingreso     *ingresoOIDC
	google      google
	http        *http.Client
	modulos     *anfitrion.Servidor
	manifiestos []sdk.Manifiesto
	archivos    sdk.Almacen
	// Correos por empresa, para que nadie use la plataforma para hacer spam.
	limiteCorreos *limite
	// Registros de empresas, que también envían correos.
	registrosIP, registrosCorreo, registrosTotal *limite
	pausaRegistro                                time.Duration
	memoria                                      *memoria
	manejador                                    http.Handler
}

// Nueva se conecta al proveedor de identidad y arma las rutas.
func Nueva(ctx context.Context, c Config, bd *pgxpool.Pool, log *slog.Logger, modulos ...sdk.Modulo) (*Plataforma, error) {
	p := &Plataforma{cfg: c, bd: bd, log: log, fallos: anfitrion.Fallos{Log: log, Detallado: !c.EsProduccion()},
		cuentas: c.cuentas(), http: clienteHTTP(), limiteCorreos: nuevoLimite(50, time.Hour),
		registrosIP: nuevoLimite(30, time.Hour), registrosCorreo: nuevoLimite(3, time.Hour), registrosTotal: nuevoLimite(200, 24*time.Hour), pausaRegistro: 2 * time.Second,
		memoria: nuevaMemoria(duraMemoria)}
	var err error
	if p.archivos, err = c.almacen(ctx, log); err != nil {
		return nil, err
	}
	if p.modulos, err = anfitrion.Nuevo(ctx, bd, p, anfitrion.Opciones{Fallos: p.fallos, Archivos: p.archivos}, modulos...); err != nil {
		return nil, err
	}
	p.manifiestos = p.modulos.Manifiestos()
	if p.ingreso, err = p.conectar(ctx); err != nil {
		return nil, err
	}
	p.manejador = p.rutas()
	return p, nil
}

// almacen elige dónde quedan los archivos: en la nube, si está configurada, o en
// este servidor.
func (c Config) almacen(ctx context.Context, log *slog.Logger) (sdk.Almacen, error) {
	if c.Nube.Activa() {
		return anfitrion.NuevaNube(ctx, c.Nube, log)
	}
	return anfitrion.NuevoDisco(c.Archivos, c.ArchivosMaximo)
}

// ProbarArchivos comprueba que se puede guardar, leer y borrar en la nube, y
// devuelve cuánto ocupa lo que ya hay.
func (p *Plataforma) ProbarArchivos(ctx context.Context) (int64, error) {
	n, ok := p.archivos.(*anfitrion.Nube)
	if !ok {
		return 0, errors.New("los archivos se guardan en este servidor: faltan las variables ARCHIVOS_S3_ (docs/archivos.md)")
	}
	return n.Probar(ctx)
}

func (p *Plataforma) ServeHTTP(w http.ResponseWriter, r *http.Request) { p.manejador.ServeHTTP(w, r) }

func (p *Plataforma) rutas() http.Handler {
	mux := http.NewServeMux()
	poner := func(patron string, f func(http.ResponseWriter, *http.Request) error) {
		mux.HandleFunc(patron, func(w http.ResponseWriter, r *http.Request) {
			ctx, cancelar := context.WithTimeout(r.Context(), 15*time.Second)
			defer cancelar()
			if r.Method != http.MethodGet { // puede cambiar quién tiene acceso a qué
				defer p.memoria.vaciar()
			}
			if err := f(w, r.WithContext(ctx)); err != nil {
				p.fallos.Responder(w, r, err)
			}
		})
	}
	// Lo que se puede pedir sin sesión tiene un límite por dirección. Es amplio
	// porque una oficina entera suele compartir una; adivinar contraseñas lo
	// frena el proveedor de identidad.
	abierta := nuevoLimite(120, time.Minute)
	limitada := func(f func(http.ResponseWriter, *http.Request) error) func(http.ResponseWriter, *http.Request) error {
		return func(w http.ResponseWriter, r *http.Request) error {
			if !abierta.permitir(p.ip(r)) {
				return &sdk.Error{Estado: 429, Codigo: "demasiadas_peticiones", Mensaje: "Hiciste muchos intentos. Espera un minuto y vuelve a probar."}
			}
			return f(w, r)
		}
	}
	mux.HandleFunc("GET /salud", func(w http.ResponseWriter, r *http.Request) {
		if err := p.bd.Ping(r.Context()); err != nil {
			http.Error(w, "sin base", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("bien"))
	})
	poner("GET /auth/entrar", limitada(p.entrar))
	poner("GET /auth/retorno", limitada(p.retorno))
	poner("POST /auth/salir", p.salir)
	poner("GET /api/opciones", p.opciones)
	poner("GET /api/yo", p.yo)
	poner("POST /api/invitacion/ver", limitada(p.verInvitacion))
	poner("POST /api/invitacion/aceptar", limitada(p.aceptarInvitacion))
	poner("GET /api/planes", limitada(p.verPlanes))
	poner("POST /api/registro", limitada(p.registrar))
	p.rutasEquipo(poner)
	p.rutasEmpresa(poner)
	p.rutasAdministracion(poner)
	mux.Handle("/api/t/", p.modulos)
	poner("/api/", func(http.ResponseWriter, *http.Request) error { return sdk.ErrNoEncontrado() })
	p.rutasPortada(mux, anfitrion.Pagina(p.cfg.Web))

	h := anfitrion.Defensas(mux)
	if !strings.HasPrefix(p.cfg.URLPublica, "https://") {
		return h
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		h.ServeHTTP(w, r)
	})
}

// opciones dice qué formas de entrar hay, para dibujar los botones. passkey
// indica que el segundo factor es una passkey y no un código.
func (p *Plataforma) opciones(w http.ResponseWriter, r *http.Request) error {
	var registro bool
	if err := p.bd.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM plataforma.oferta)`).Scan(&registro); err != nil {
		return err
	}
	return anfitrion.JSON(w, 200, map[string]bool{"google": p.cfg.GoogleID != "", "registro": registro, "passkey": p.cfg.esRauthy()})
}

// consulta es lo común a una conexión y a una transacción.
type consulta interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// auditar registra lo que pasa en la plataforma, sin datos personales.
func auditar(ctx context.Context, q consulta, e evento) error {
	_, err := q.Exec(ctx, `INSERT INTO plataforma.auditoria (usuario_id, tenant_id, accion, objeto) VALUES ($1, $2, $3, $4)`, e.usuario, e.tenant, e.accion, e.objeto)
	return err
}

// evento es algo que pasó en la plataforma. usuario es nil si se hizo desde la
// terminal, y tenant si no corresponde a una empresa.
type evento struct {
	usuario, tenant *string
	accion, objeto  string
}
