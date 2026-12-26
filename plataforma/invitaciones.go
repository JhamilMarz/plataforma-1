package plataforma

import (
	"context"
	"errors"
	"net/http"
	"net/mail"
	"net/url"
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
	// Solo en la invitación a una empresa.
	tenant  *string
	empresa string
	roles   []string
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

func (p *Plataforma) invitar(ctx context.Context, i invitacion) error {
	return pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) error { return p.invitarEn(ctx, tx, i) })
}

// invitarEn reemplaza cualquier invitación pendiente igual. Si el correo no
// sale, la transacción se deshace y no queda nada guardado.
func (p *Plataforma) invitarEn(ctx context.Context, tx pgx.Tx, i invitacion) error {
	codigo := nuevoCodigo()
	if _, err := tx.Exec(ctx, `UPDATE plataforma.invitacion SET vence_en = now()
		WHERE correo = $1 AND tenant_id IS NOT DISTINCT FROM $2 AND aceptada_en IS NULL AND vence_en > now()`, i.correo, i.tenant); err != nil {
		return err
	}
	var id string
	if err := tx.QueryRow(ctx, `INSERT INTO plataforma.invitacion (huella, correo, super_admin, creada_por, tenant_id, vence_en)
		VALUES ($1, $2, $3, $4, $5, now() + $6::interval) RETURNING id::text`,
		huella(codigo), i.correo, i.superAdmin, i.creadaPor, i.tenant, duraInvitacion).Scan(&id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO plataforma.invitacion_rol (tenant_id, invitacion_id, rol_id) SELECT DISTINCT $1::uuid, $2::uuid, unnest($3::uuid[])`,
		i.tenant, id, i.roles); err != nil {
		return rolAjeno(err, "invitacion_rol_rol")
	}
	if err := auditar(ctx, tx, evento{usuario: i.creadaPor, tenant: i.tenant, accion: "invitacion.creada", objeto: id}); err != nil {
		return err
	}
	asunto, texto := "Te invitaron a la plataforma", "Te invitaron a administrar la plataforma."
	if i.tenant != nil {
		asunto, texto = "Te invitaron a "+i.empresa, "Te invitaron a trabajar en "+i.empresa+"."
	}
	// El código va después de #, que el navegador no envía al servidor ni
	// queda en sus registros.
	if err := p.cfg.Correo.Enviar(ctx, i.correo, asunto, texto+"\n\nAbre este enlace para aceptar:\n\n"+
		p.cfg.URLPublica+"/invitacion#"+codigo+"\n\nVence en 7 días. Si no esperabas esta invitación, ignora este mensaje.\n"); err != nil {
		p.log.Error("enviar correo", "error", err)
		return &sdk.Error{Estado: 502, Codigo: "correo_no_enviado", Mensaje: "No se pudo enviar el correo de invitación. Intenta de nuevo en unos minutos."}
	}
	return nil
}

const invitacionVigente = `FROM plataforma.invitacion WHERE huella = $1 AND aceptada_en IS NULL AND vence_en > now()`

type respuestaInvitacion struct {
	Correo string `json:"correo"`
	// Nueva indica que la persona aún no tiene cuenta.
	Nueva      bool `json:"nueva"`
	SuperAdmin bool `json:"super_admin"`
	// Empresa va vacía en la invitación de un super admin.
	Empresa string `json:"empresa"`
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
		NOT EXISTS (SELECT 1 FROM plataforma.usuario u WHERE u.correo = invitacion.correo),
		coalesce((SELECT nombre FROM plataforma.tenant t WHERE t.id = tenant_id), '') `+invitacionVigente, huella(d.Codigo)).
		Scan(&i.Correo, &i.SuperAdmin, &i.Nueva, &i.Empresa)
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
	var usuario, destino string
	err := pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) error {
		var id, correo string
		var superAdmin bool
		var tenant *string
		err := tx.QueryRow(ctx, `SELECT id::text, correo, super_admin, tenant_id::text `+invitacionVigente+` FOR UPDATE`, huella(d.Codigo)).Scan(&id, &correo, &superAdmin, &tenant)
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
		if tenant != nil {
			if err := tx.QueryRow(ctx, `SELECT '/t/' || slug FROM plataforma.tenant WHERE id = $1`, tenant).Scan(&destino); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO plataforma.membresia (tenant_id, usuario_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, tenant, usuario); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO plataforma.membresia_rol (tenant_id, usuario_id, rol_id)
				SELECT tenant_id, $3, rol_id FROM plataforma.invitacion_rol WHERE tenant_id = $1 AND invitacion_id = $2 ON CONFLICT DO NOTHING`, tenant, id, usuario); err != nil {
				return err
			}
		}
		return auditar(ctx, tx, evento{usuario: &usuario, tenant: tenant, accion: "invitacion.aceptada", objeto: id})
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
	q := url.Values{}
	if destino != "" {
		q.Set("volver", destino)
	}
	if conClave {
		return anfitrion.JSON(w, 200, map[string]string{"paso": "correo"})
	}
	if nueva {
		q.Set("metodo", "google")
	}
	return anfitrion.JSON(w, 200, map[string]string{"paso": "entrar", "url": "/auth/entrar?" + q.Encode()})
}
