package plataforma

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"

	"plataforma/plataforma/keycloak"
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
	DobleFactor bool // entró con el código de verificación
	Demo        bool
}

type sesionNueva struct {
	usuario     string
	dobleFactor bool
	duracion    duracion
	token       *oauth2.Token // nil en la Demo, que no pasa por Keycloak
}

// abrirSesion crea la sesión y su cookie.
func (p *Plataforma) abrirSesion(ctx context.Context, w http.ResponseWriter, s sesionNueva) error {
	codigo := nuevoCodigo()
	h := huella(codigo)
	var refresh []byte
	renovar := time.Now().Add(s.duracion.total)
	if s.token != nil {
		refresh, renovar = p.cifrar([]byte(s.token.RefreshToken), h), renovarEn(s.token)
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

func renovarEn(tok *oauth2.Token) time.Time { return tok.Expiry.Add(-time.Minute) }

// sesionDe devuelve la sesión de la petición o anfitrion.ErrSinSesion.
func (p *Plataforma) sesionDe(r *http.Request) (*sesion, error) {
	ctx := r.Context()
	codigo := p.cookie(r, "sesion")
	if codigo == "" {
		return nil, anfitrion.ErrSinSesion
	}
	s := &sesion{huella: huella(codigo)}
	var vigente, renovar, vista bool
	err := p.bd.QueryRow(ctx, `
		SELECT u.id::text, u.nombre, u.correo, u.super_admin, s.doble_factor, u.demo,
		  u.activo AND now() < s.vence_en AND now() < s.vista_en + s.inactividad,
		  s.renovar_en <= now(), s.vista_en < now() - interval '1 minute'
		FROM plataforma.sesion s JOIN plataforma.usuario u ON u.id = s.usuario_id
		WHERE s.huella = $1`, s.huella).
		Scan(&s.UsuarioID, &s.Nombre, &s.Correo, &s.SuperAdmin, &s.DobleFactor, &s.Demo, &vigente, &renovar, &vista)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, anfitrion.ErrSinSesion
	}
	if err != nil {
		return nil, err
	}
	if vigente && renovar {
		if vigente, err = p.renovar(ctx, s.huella); err != nil {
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
	return s, nil
}

// renovar cambia el refresh token por uno nuevo, lo que confirma que Keycloak
// aún acepta la sesión. Cada token sirve una sola vez: si otra petición ya lo
// está cambiando, esta sigue sin esperar.
func (p *Plataforma) renovar(ctx context.Context, h []byte) (vigente bool, err error) {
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
		refresh, err := p.descifrar(cifrado, h)
		if err != nil { // cambió CLAVE_SESIONES
			vigente = false
			return nil
		}
		tok, err := p.oauth.TokenSource(oidc.ClientContext(ctx, p.http), &oauth2.Token{RefreshToken: string(refresh)}).Token()
		if rechazo, ok := errors.AsType[*oauth2.RetrieveError](err); ok && rechazo.ErrorCode == "invalid_grant" {
			vigente = false
			return nil
		}
		if err != nil {
			// Keycloak no responde. La sesión sigue, con sus propios
			// límites, y se vuelve a intentar en un minuto.
			p.log.Warn("no se pudo renovar una sesión con Keycloak")
			_, err = tx.Exec(ctx, `UPDATE plataforma.sesion SET renovar_en = now() + interval '1 minute' WHERE huella = $1`, h)
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE plataforma.sesion SET refresh = $2, renovar_en = $3 WHERE huella = $1`,
			h, p.cifrar([]byte(tok.RefreshToken), h), renovarEn(tok))
		return err
	})
	return vigente, err
}

// cerrarSesion la borra aquí y en Keycloak, para que volver a entrar pida la
// contraseña.
func (p *Plataforma) cerrarSesion(ctx context.Context, h []byte) error {
	var cifrado []byte
	err := p.bd.QueryRow(ctx, `DELETE FROM plataforma.sesion WHERE huella = $1 RETURNING refresh`, h).Scan(&cifrado)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if refresh, err := p.descifrar(cifrado, h); err == nil {
		p.cerrarEnKeycloak(ctx, string(refresh))
	}
	return nil
}

func (p *Plataforma) cerrarEnKeycloak(ctx context.Context, refresh string) {
	f := url.Values{"client_id": {keycloak.ClienteWeb}, "client_secret": {p.cfg.WebClave}, "refresh_token": {refresh}}
	r, err := http.NewRequestWithContext(ctx, "POST", p.urlCierre, strings.NewReader(f.Encode()))
	if err != nil {
		return
	}
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := p.http.Do(r)
	if err != nil {
		p.log.Warn("no se pudo cerrar una sesión en Keycloak")
		return
	}
	resp.Body.Close()
}

// Limpiar cierra las sesiones vencidas y reinicia la Demo, hasta que ctx termine.
func (p *Plataforma) Limpiar(ctx context.Context) {
	for t := time.NewTicker(10 * time.Minute); ; {
		if err := errors.Join(p.limpiarUna(ctx), p.reiniciarDemoSiToca(ctx)); err != nil && ctx.Err() == nil {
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
	// SuperAdmin: "" si no lo es, "falta_codigo" si entró sin el código de
	// verificación, o "activo".
	SuperAdmin string         `json:"super_admin"`
	Empresas   []empresaBreve `json:"empresas"`
	// Soporte son las empresas con un acceso de soporte abierto.
	Soporte []empresaBreve `json:"soporte"`
	Demo    bool           `json:"demo"`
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
	y := respuestaYo{ID: s.UsuarioID, Nombre: s.Nombre, Correo: s.Correo, Demo: s.Demo}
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
	return anfitrion.JSON(w, 200, y)
}
