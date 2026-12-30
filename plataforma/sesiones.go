package plataforma

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"

	"plataforma/sdk/anfitrion"
)

// Cuánto dura una sesión.
type duracion struct{ inactividad, total time.Duration }

var (
	duracionUsuario    = duracion{12 * time.Hour, 7 * 24 * time.Hour}
	duracionSuperAdmin = duracion{30 * time.Minute, 8 * time.Hour}
)

// sesion es quién hace la petición.
type sesion struct {
	huella      []byte
	UsuarioID   string
	Nombre      string
	Correo      string
	SuperAdmin  bool // la cuenta es de super admin
	DobleFactor bool // entró con el segundo factor
}

type sesionNueva struct {
	usuario     string
	dobleFactor bool
	duracion    duracion
	credencial  *credencial // nil con Google
}

// credencial es lo que dio el proveedor de identidad. Se guarda cifrada.
type credencial struct {
	Refresh string // renueva la sesión
	ID      string // la cierra
	vence   time.Time
}

func (p *Plataforma) cifrarCredencial(c credencial, h []byte) []byte {
	b, _ := json.Marshal(c) // dos textos no pueden fallar
	return p.cifrar(b, h)
}

func (p *Plataforma) descifrarCredencial(cifrado, h []byte) (c credencial, err error) {
	b, err := p.descifrar(cifrado, h)
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(b, &c)
}

// abrirSesion crea la sesión y su cookie.
func (p *Plataforma) abrirSesion(ctx context.Context, w http.ResponseWriter, s sesionNueva) error {
	codigo := nuevoCodigo()
	h := huella(codigo)
	var refresh []byte
	renovar := time.Now().Add(s.duracion.total)
	if s.credencial != nil {
		refresh, renovar = p.cifrarCredencial(*s.credencial, h), renovarEn(s.credencial.vence)
	}
	err := pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO plataforma.sesion (huella, usuario_id, doble_factor, refresh, renovar_en, inactividad, vence_en)
			VALUES ($1, $2, $3, $4, $5, $6, now() + $7::interval)`,
			h, s.usuario, s.dobleFactor, refresh, renovar, s.duracion.inactividad, s.duracion.total); err != nil {
			return err
		}
		return auditar(ctx, tx, evento{usuario: &s.usuario, accion: "sesion.iniciada"})
	})
	if err != nil {
		return err
	}
	p.ponerCookie(w, "sesion", codigo, s.duracion.total)
	return nil
}

func renovarEn(vence time.Time) time.Time { return vence.Add(-time.Minute) }

// sesionDe devuelve la sesión de la petición o anfitrion.ErrSinSesion.
func (p *Plataforma) sesionDe(r *http.Request) (*sesion, error) {
	ctx := r.Context()
	codigo := p.cookie(r, "sesion")
	if codigo == "" {
		return nil, anfitrion.ErrSinSesion
	}
	h := huella(codigo)
	recordada, version := p.memoria.leer(h)
	if recordada != nil {
		return recordada, nil
	}
	s := &sesion{huella: h}
	var vigente, renovar, vista bool
	var renovarEnSeg, venceEnSeg float64
	err := p.bd.QueryRow(ctx, `
		SELECT u.id::text, u.nombre, u.correo, u.super_admin, s.doble_factor,
		  u.activo AND now() < s.vence_en AND now() < s.vista_en + s.inactividad,
		  s.renovar_en <= now(), s.vista_en < now() - interval '1 minute',
		  extract(epoch FROM s.renovar_en - now())::float8, extract(epoch FROM s.vence_en - now())::float8
		FROM plataforma.sesion s JOIN plataforma.usuario u ON u.id = s.usuario_id
		WHERE s.huella = $1`, s.huella).
		Scan(&s.UsuarioID, &s.Nombre, &s.Correo, &s.SuperAdmin, &s.DobleFactor, &vigente, &renovar, &vista, &renovarEnSeg, &venceEnSeg)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, anfitrion.ErrSinSesion
	}
	if err != nil {
		return nil, err
	}
	revisar := segundos(renovarEnSeg) // cuánto falta para volver a renovarla
	if vigente && renovar {
		if vigente, revisar, err = p.renovar(ctx, s.huella); err != nil {
			return nil, err
		}
	}
	if !vigente {
		return nil, errors.Join(p.cerrarSesion(ctx, s.huella), anfitrion.ErrSinSesion)
	}
	if vista { // una escritura por minuto como máximo
		if _, err := p.bd.Exec(ctx, `UPDATE plataforma.sesion SET vista_en = now() WHERE huella = $1`, s.huella); err != nil {
			return nil, err
		}
	}
	// La de un super admin se lee siempre: son pocas y su acceso es total.
	if !s.SuperAdmin {
		p.memoria.guardar(*s, min(revisar, segundos(venceEnSeg)), version)
	}
	return s, nil
}

func segundos(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// renovar cambia el refresh token por uno nuevo, lo que confirma que el
// proveedor de identidad aún acepta la sesión. Cada token sirve una sola vez: si otra petición ya lo
// está cambiando, esta sigue sin esperar. revisar dice cuánto falta para la
// próxima vez, o cero si no se sabe.
func (p *Plataforma) renovar(ctx context.Context, h []byte) (vigente bool, revisar time.Duration, err error) {
	vigente = true
	err = pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) error {
		var cifrado []byte
		err := tx.QueryRow(ctx, `SELECT refresh FROM plataforma.sesion WHERE huella = $1 AND renovar_en <= now() FOR UPDATE SKIP LOCKED`, h).Scan(&cifrado)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		cred, err := p.descifrarCredencial(cifrado, h)
		if err != nil { // cambió CLAVE_SESIONES
			vigente = false
			return nil
		}
		tok, err := p.ingreso.oauth.TokenSource(oidc.ClientContext(ctx, p.http), &oauth2.Token{RefreshToken: cred.Refresh}).Token()
		if rechazo, ok := errors.AsType[*oauth2.RetrieveError](err); ok && rechazo.ErrorCode == "invalid_grant" {
			vigente = false
			return nil
		}
		if err != nil {
			// El proveedor no responde. La sesión sigue, con sus propios
			// límites, y se vuelve a intentar en un minuto.
			p.log.Warn("no se pudo renovar una sesión con el proveedor de identidad", "motivo", motivoRenovar(err))
			_, err = tx.Exec(ctx, `UPDATE plataforma.sesion SET renovar_en = now() + interval '1 minute' WHERE huella = $1`, h)
			return err
		}
		cred.Refresh = tok.RefreshToken
		_, err = tx.Exec(ctx, `UPDATE plataforma.sesion SET refresh = $2, renovar_en = $3 WHERE huella = $1`,
			h, p.cifrarCredencial(cred, h), renovarEn(tok.Expiry))
		revisar = time.Until(renovarEn(tok.Expiry))
		return err
	})
	return vigente, revisar, err
}

// cerrarSesion la borra aquí y en el proveedor, para que volver a entrar pida la
// contraseña.
func (p *Plataforma) cerrarSesion(ctx context.Context, h []byte) error {
	defer p.memoria.vaciar()
	var cifrado []byte
	err := p.bd.QueryRow(ctx, `DELETE FROM plataforma.sesion WHERE huella = $1 RETURNING refresh`, h).Scan(&cifrado)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if cred, err := p.descifrarCredencial(cifrado, h); err == nil {
		p.cerrarEnProveedor(ctx, &cred)
	}
	return nil
}

// cerrarEnProveedor cierra allí la sesión. Keycloak la busca por el refresh
// token y Rauthy por el token de identidad.
func (p *Plataforma) cerrarEnProveedor(ctx context.Context, c *credencial) {
	if c == nil {
		return
	}
	f := url.Values{"id_token_hint": {c.ID}}
	if !p.cfg.esRauthy() {
		f = url.Values{"client_id": {clienteWeb}, "client_secret": {p.cfg.WebClave}, "refresh_token": {c.Refresh}}
	}
	r, err := http.NewRequestWithContext(ctx, "POST", p.ingreso.cierre, strings.NewReader(f.Encode()))
	if err != nil {
		return
	}
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := p.http.Do(r)
	if err != nil {
		p.log.Warn("no se pudo cerrar una sesión en el proveedor de identidad")
		return
	}
	resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		p.log.Warn("el proveedor de identidad no cerró una sesión", "estado", resp.StatusCode)
	}
}

// Limpiar cierra las sesiones y los registros vencidos, hasta que ctx termine.
func (p *Plataforma) Limpiar(ctx context.Context) {
	for t := time.NewTicker(10 * time.Minute); ; {
		p.memoria.limpiar()
		if err := p.limpiarUna(ctx); err != nil && ctx.Err() == nil {
			p.log.Error("tareas periódicas", "error", err)
		}
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
	}
}

func (p *Plataforma) limpiarUna(ctx context.Context) error {
	filas, err := p.bd.Query(ctx, `SELECT huella FROM plataforma.sesion WHERE now() >= vence_en OR now() >= vista_en + inactividad LIMIT 500`)
	if err != nil {
		return err
	}
	hs, err := pgx.CollectRows(filas, pgx.RowTo[[]byte])
	_, fallo := p.bd.Exec(ctx, `DELETE FROM plataforma.registro WHERE vence_en <= now()`)
	err = errors.Join(err, fallo)
	for _, h := range hs {
		err = errors.Join(err, p.cerrarSesion(ctx, h))
	}
	return err
}

func (p *Plataforma) salir(w http.ResponseWriter, r *http.Request) error {
	if codigo := p.cookie(r, "sesion"); codigo != "" {
		if err := p.cerrarSesion(r.Context(), huella(codigo)); err != nil {
			return err
		}
	}
	p.ponerCookie(w, "sesion", "", -1)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// Con https, el prefijo __Host- impide que otro subdominio ponga la cookie.
// Sin https, que solo se permite en desarrollo, algunos navegadores la
// rechazarían.
func (p *Plataforma) nombreCookie(nombre string) (string, bool) {
	if strings.HasPrefix(p.cfg.URLPublica, "https://") {
		return "__Host-" + nombre, true
	}
	return nombre, false
}

func (p *Plataforma) ponerCookie(w http.ResponseWriter, nombre, valor string, dura time.Duration) {
	n, segura := p.nombreCookie(nombre)
	c := &http.Cookie{Name: n, Value: valor, Path: "/", HttpOnly: true, Secure: segura, SameSite: http.SameSiteLaxMode, MaxAge: int(dura.Seconds())}
	if dura < 0 {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

func (p *Plataforma) cookie(r *http.Request, nombre string) string {
	n, _ := p.nombreCookie(nombre)
	c, err := r.Cookie(n)
	if err != nil {
		return ""
	}
	return c.Value
}

type respuestaYo struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
	// SuperAdmin: "" si no lo es, "falta_codigo" si entró sin el segundo
	// factor, o "activo".
	SuperAdmin string         `json:"super_admin"`
	Empresas   []empresaBreve `json:"empresas"`
	// Soporte son las empresas con un acceso de soporte abierto.
	Soporte []empresaBreve `json:"soporte"`
	// Registro indica que puede registrar otra empresa.
	Registro bool `json:"registro"`
}

type empresaBreve struct {
	Slug   string `json:"slug"`
	Nombre string `json:"nombre"`
}

func (p *Plataforma) yo(w http.ResponseWriter, r *http.Request) error {
	s, err := p.sesionDe(r)
	if err != nil {
		return err
	}
	y := respuestaYo{ID: s.UsuarioID, Nombre: s.Nombre, Correo: s.Correo}
	if s.SuperAdmin {
		y.SuperAdmin = "falta_codigo"
		if s.DobleFactor {
			y.SuperAdmin = "activo"
		}
	}
	if y.Empresas, err = filas[empresaBreve](r.Context(), p.bd, `SELECT t.slug, t.nombre FROM plataforma.membresia m
		JOIN plataforma.tenant t ON t.id = m.tenant_id WHERE m.usuario_id = $1 AND t.activa ORDER BY t.nombre`, s.UsuarioID); err != nil {
		return err
	}
	if y.Soporte, err = filas[empresaBreve](r.Context(), p.bd, `SELECT DISTINCT t.slug, t.nombre FROM plataforma.soporte x
		JOIN plataforma.tenant t ON t.id = x.tenant_id WHERE x.usuario_id = $1 AND x.hasta > now() AND $2 ORDER BY t.nombre`,
		s.UsuarioID, s.SuperAdmin && s.DobleFactor); err != nil {
		return err
	}
	if err := p.bd.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM plataforma.oferta)`).Scan(&y.Registro); err != nil {
		return err
	}
	return anfitrion.JSON(w, 200, y)
}

// motivoRenovar resume el fallo sin la respuesta, que puede traer datos.
func motivoRenovar(err error) string {
	if r, ok := errors.AsType[*oauth2.RetrieveError](err); ok {
		return r.Response.Status + " " + r.ErrorCode
	}
	return "sin respuesta"
}
