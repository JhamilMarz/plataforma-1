package plataforma

import (
	"context"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

const (
	duraInvitacion = 7 * 24 * time.Hour
	duraEnlace     = 30 * time.Minute // el que envía Keycloak para crear la contraseña
)

var errInvitacion = &sdk.Error{Estado: 404, Codigo: "invitacion_invalida",
	Mensaje: "Esta invitación ya se usó o venció. Pide una nueva a quien te invitó."}

type invitacion struct {
	correo     string
	superAdmin bool
	creadaPor  *string
}

// normalizarCorreo deja una sola forma de escribir cada correo.
func normalizarCorreo(v string) (string, bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	d, err := mail.ParseAddress(v)
	return v, err == nil && d.Address == v && len(v) <= 254
}

// InvitarSuperAdmin crea la invitación y envía el correo. Solo se usa desde la
// terminal del servidor. Si la persona ya lo es, le permite configurar de
// nuevo su código de verificación.
func (p *Plataforma) InvitarSuperAdmin(ctx context.Context, correo string) error {
	correo, ok := normalizarCorreo(correo)
	if !ok {
		return errors.New("el correo no es válido")
	}
	return p.invitar(ctx, invitacion{correo: correo, superAdmin: true})
}

// invitar reemplaza cualquier invitación pendiente igual. Si el correo no
// sale, no queda nada guardado.
func (p *Plataforma) invitar(ctx context.Context, i invitacion) error {
	codigo := nuevoCodigo()
	return pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE plataforma.invitacion SET vence_en = now()
			WHERE correo = $1 AND super_admin = $2 AND aceptada_en IS NULL AND vence_en > now()`, i.correo, i.superAdmin); err != nil {
			return err
		}
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO plataforma.invitacion (huella, correo, super_admin, creada_por, vence_en)
			VALUES ($1, $2, $3, $4, now() + $5::interval) RETURNING id::text`,
			huella(codigo), i.correo, i.superAdmin, i.creadaPor, duraInvitacion).Scan(&id); err != nil {
			return err
		}
		if err := auditar(ctx, tx, i.creadaPor, "invitacion.creada", id); err != nil {
			return err
		}
		// El código va después de #, que el navegador no envía al servidor ni
		// queda en sus registros.
		err := p.cfg.Correo.Enviar(ctx, i.correo, "Te invitaron a la plataforma",
			"Te invitaron a administrar la plataforma.\n\nAbre este enlace para aceptar:\n\n"+
				p.cfg.URLPublica+"/invitacion#"+codigo+"\n\nVence en 7 días. Si no esperabas esta invitación, ignora este mensaje.\n")
		if err != nil {
			p.log.Error("enviar correo", "error", err)
			return &sdk.Error{Estado: 502, Codigo: "correo_no_enviado", Mensaje: "No se pudo enviar el correo de invitación. Intenta de nuevo en unos minutos."}
		}
		return nil
	})
}

const invitacionVigente = `FROM plataforma.invitacion WHERE huella = $1 AND aceptada_en IS NULL AND vence_en > now()`

type respuestaInvitacion struct {
	Correo string `json:"correo"`
	// Nueva indica que la persona aún no tiene cuenta.
	Nueva      bool `json:"nueva"`
	SuperAdmin bool `json:"super_admin"`
}

func (p *Plataforma) verInvitacion(w http.ResponseWriter, r *http.Request) error {
	var d struct {
		Codigo string `json:"codigo"`
	}
	if err := sdk.LeerJSON(w, r, &d); err != nil {
		return err
	}
	var i respuestaInvitacion
	err := p.bd.QueryRow(r.Context(), `SELECT correo, super_admin,
		NOT EXISTS (SELECT 1 FROM plataforma.usuario u WHERE u.correo = invitacion.correo) `+invitacionVigente, huella(d.Codigo)).
		Scan(&i.Correo, &i.SuperAdmin, &i.Nueva)
	if errors.Is(err, pgx.ErrNoRows) {
		return errInvitacion
	}
	if err != nil {
		return err
	}
	return anfitrion.JSON(w, 200, i)
}

type entradaAceptar struct {
	Codigo string `json:"codigo"`
	Nombre string `json:"nombre"`
	// Metodo es "google" o "clave". Solo importa si la cuenta es nueva y no
	// es de super admin.
	Metodo string `json:"metodo"`
}

// aceptarInvitacion crea la cuenta. Quien recibe el correo demuestra que es
// suyo, pero para entrar igual debe usar Google o crear su contraseña.
func (p *Plataforma) aceptarInvitacion(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var d entradaAceptar
	if err := sdk.LeerJSON(w, r, &d); err != nil {
		return err
	}
	conGoogle := d.Metodo == "google" && p.cfg.GoogleID != ""
	conClave := false
	nueva := false
	var usuario string
	err := pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) error {
		var id, correo string
		var superAdmin bool
		err := tx.QueryRow(ctx, `SELECT id::text, correo, super_admin `+invitacionVigente+` FOR UPDATE`, huella(d.Codigo)).Scan(&id, &correo, &superAdmin)
		if errors.Is(err, pgx.ErrNoRows) {
			return errInvitacion
		}
		if err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `SELECT id::text FROM plataforma.usuario WHERE correo = $1`, correo).Scan(&usuario)
		if nueva = errors.Is(err, pgx.ErrNoRows); nueva {
			d.Nombre = strings.TrimSpace(d.Nombre)
			if n := utf8.RuneCountInString(d.Nombre); n == 0 || n > 120 {
				return sdk.ErrDatos(map[string]string{"nombre": "Escribe tu nombre, de hasta 120 letras."})
			}
			err = tx.QueryRow(ctx, `INSERT INTO plataforma.usuario (correo, nombre) VALUES ($1, $2) RETURNING id::text`, correo, d.Nombre).Scan(&usuario)
		}
		if err != nil {
			return err
		}
		if nueva || superAdmin {
			// Si algo falla después, la cuenta de Keycloak queda sin uso y se
			// aprovecha en el próximo intento.
			cuenta, err := p.cuentas.Asegurar(ctx, correo, d.Nombre)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO plataforma.identidad (emisor, sujeto, usuario_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, p.emisor, cuenta, usuario); err != nil {
				return err
			}
			if superAdmin {
				if err := p.cuentas.ExigirDobleFactor(ctx, cuenta); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, `UPDATE plataforma.usuario SET super_admin = true WHERE id = $1`, usuario); err != nil {
					return err
				}
				// Las sesiones abiertas tenían límites más largos.
				if _, err := tx.Exec(ctx, `DELETE FROM plataforma.sesion WHERE usuario_id = $1`, usuario); err != nil {
					return err
				}
			}
			// El código de verificación acompaña a la contraseña, así que el
			// super admin siempre necesita una.
			if conClave = superAdmin || !conGoogle; conClave {
				if err := p.cuentas.EnviarCreacionDeClave(ctx, cuenta, duraEnlace); err != nil {
					return err
				}
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE plataforma.invitacion SET aceptada_en = now() WHERE id = $1`, id); err != nil {
			return err
		}
		return auditar(ctx, tx, &usuario, "invitacion.aceptada", id)
	})
	if err != nil {
		return err
	}
	// En este navegador puede haber entrado otra persona.
	if s, err := p.sesionDe(r); err == nil && s.UsuarioID != usuario {
		if err := p.cerrarSesion(ctx, s.huella); err != nil {
			return err
		}
		p.ponerCookie(w, "sesion", "", -1)
	}
	resp := map[string]string{"paso": "entrar", "url": "/auth/entrar"}
	if conClave {
		resp = map[string]string{"paso": "correo"}
	} else if nueva {
		resp["url"] = "/auth/entrar?metodo=google"
	}
	return anfitrion.JSON(w, 200, resp)
}
