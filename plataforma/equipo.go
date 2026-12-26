package plataforma

import (
	"context"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

// El equipo de una empresa: personas, invitaciones y roles. Toda consulta
// filtra por la empresa de la URL, que Resolver ya comprobó.

type miembro struct {
	ID     string   `json:"id"`
	Nombre string   `json:"nombre"`
	Correo string   `json:"correo"`
	Roles  []string `json:"roles"`
}

type pendiente struct {
	ID      string    `json:"id"`
	Correo  string    `json:"correo"`
	Roles   []string  `json:"roles"`
	VenceEn time.Time `json:"vence_en"`
}

type rol struct {
	ID         string   `json:"id"`
	Nombre     string   `json:"nombre"`
	Administra bool     `json:"administra"`
	Permisos   []string `json:"permisos"`
}

type permiso struct {
	ID    string `json:"id"`
	Texto string `json:"texto"`
}

type moduloPermisos struct {
	Nombre   string    `json:"nombre"`
	Permisos []permiso `json:"permisos"`
}

type respuestaEquipo struct {
	Miembros     []miembro        `json:"miembros"`
	Invitaciones []pendiente      `json:"invitaciones"`
	Roles        []rol            `json:"roles"`
	Modulos      []moduloPermisos `json:"modulos"`
	Soporte      []accesoSoporte  `json:"soporte"`
}

// accesoSoporte muestra a la empresa quién vio sus datos y por qué.
type accesoSoporte struct {
	ID      string    `json:"id"`
	Persona string    `json:"persona"`
	Motivo  string    `json:"motivo"`
	Desde   time.Time `json:"desde"`
	Hasta   time.Time `json:"hasta"`
}

func (p *Plataforma) rutasEquipo(poner func(string, func(http.ResponseWriter, *http.Request) error)) {
	// administra exige el permiso y entrega la empresa ya comprobada.
	administra := func(f func(http.ResponseWriter, *http.Request, anfitrion.Acceso) error) func(http.ResponseWriter, *http.Request) error {
		return func(w http.ResponseWriter, r *http.Request) error {
			a, err := p.Resolver(r, r.PathValue("empresa"))
			if err != nil {
				return err
			}
			if !a.Permisos[permisoEquipo] {
				return anfitrion.ErrSinAcceso
			}
			return f(w, r, a)
		}
	}
	const base = "/api/t/{empresa}/equipo"
	poner("GET "+base, administra(p.verEquipo))
	poner("POST "+base+"/invitaciones", administra(p.invitarMiembro))
	poner("DELETE "+base+"/invitaciones/{id}", administra(p.anularInvitacion))
	poner("PUT "+base+"/miembros/{id}", administra(p.cambiarMiembro))
	poner("DELETE "+base+"/miembros/{id}", administra(p.quitarMiembro))
	poner("POST "+base+"/roles", administra(p.guardarRol))
	poner("PUT "+base+"/roles/{id}", administra(p.guardarRol))
	poner("DELETE "+base+"/roles/{id}", administra(p.borrarRol))
}

func filas[T any](ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, sql string, args ...any) ([]T, error) {
	rs, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	v, err := pgx.CollectRows(rs, pgx.RowToStructByPos[T])
	if v == nil {
		v = []T{}
	}
	return v, err
}

func (p *Plataforma) verEquipo(w http.ResponseWriter, r *http.Request, a anfitrion.Acceso) error {
	ctx, t := r.Context(), a.Empresa.ID
	var e respuestaEquipo
	var err error
	if e.Miembros, err = filas[miembro](ctx, p.bd, `
		SELECT u.id::text, u.nombre, u.correo,
		  ARRAY(SELECT rol_id::text FROM plataforma.membresia_rol mr WHERE mr.tenant_id = m.tenant_id AND mr.usuario_id = m.usuario_id)
		FROM plataforma.membresia m JOIN plataforma.usuario u ON u.id = m.usuario_id
		WHERE m.tenant_id = $1 ORDER BY u.nombre, u.id`, t); err != nil {
		return err
	}
	if e.Invitaciones, err = filas[pendiente](ctx, p.bd, `
		SELECT id::text, correo, ARRAY(SELECT rol_id::text FROM plataforma.invitacion_rol ir WHERE ir.tenant_id = i.tenant_id AND ir.invitacion_id = i.id), vence_en
		FROM plataforma.invitacion i WHERE tenant_id = $1 AND aceptada_en IS NULL AND vence_en > now() ORDER BY id DESC`, t); err != nil {
		return err
	}
	if e.Roles, err = filas[rol](ctx, p.bd, `
		SELECT id::text, nombre, administra, ARRAY(SELECT permiso FROM plataforma.rol_permiso rp WHERE rp.tenant_id = r.tenant_id AND rp.rol_id = r.id ORDER BY 1)
		FROM plataforma.rol r WHERE tenant_id = $1 ORDER BY administra DESC, nombre`, t); err != nil {
		return err
	}
	if e.Soporte, err = filas[accesoSoporte](ctx, p.bd, `SELECT x.id::text, u.nombre, x.motivo, x.desde, x.hasta
		FROM plataforma.soporte x JOIN plataforma.usuario u ON u.id = x.usuario_id WHERE x.tenant_id = $1 ORDER BY x.id DESC LIMIT 20`, t); err != nil {
		return err
	}
	e.Modulos = []moduloPermisos{}
	for _, m := range p.manifiestos {
		if !a.Modulos[m.ID] {
			continue
		}
		mp := moduloPermisos{Nombre: m.Nombre}
		for _, id := range slices.Sorted(maps.Keys(m.Permisos)) {
			mp.Permisos = append(mp.Permisos, permiso{id, m.Permisos[id]})
		}
		e.Modulos = append(e.Modulos, mp)
	}
	return anfitrion.JSON(w, 200, e)
}

// enEmpresa ejecuta un cambio del equipo. Los cambios de una empresa van de a
// uno, y al final siempre debe quedar alguien que la administre.
func (p *Plataforma) enEmpresa(w http.ResponseWriter, r *http.Request, a anfitrion.Acceso, accion, objeto string, f func(ctx context.Context, tx pgx.Tx) error) error {
	ctx := r.Context()
	err := pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM plataforma.tenant WHERE id = $1 FOR UPDATE`, a.Empresa.ID); err != nil {
			return err
		}
		if err := f(ctx, tx); err != nil {
			return err
		}
		var queda bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM plataforma.membresia_rol mr
			JOIN plataforma.rol r ON (r.tenant_id, r.id) = (mr.tenant_id, mr.rol_id)
			JOIN plataforma.usuario u ON u.id = mr.usuario_id
			WHERE mr.tenant_id = $1 AND r.administra AND u.activo)`, a.Empresa.ID).Scan(&queda); err != nil {
			return err
		}
		if !queda {
			return sdk.ErrConflicto("La empresa necesita al menos una persona que la administre. Da ese rol a otra antes de quitarlo aquí.")
		}
		return auditar(ctx, tx, evento{usuario: &a.Usuario.ID, tenant: &a.Empresa.ID, accion: accion, objeto: objeto})
	})
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func idDeRuta(r *http.Request) (string, error) {
	id := r.PathValue("id")
	if !sdk.EsID(id) {
		return "", sdk.ErrNoEncontrado()
	}
	return id, nil
}

func exigirRoles(ids []string) error {
	if len(ids) == 0 || slices.ContainsFunc(ids, func(id string) bool { return !sdk.EsID(id) }) {
		return sdk.ErrDatos(map[string]string{"roles": "Elige al menos un rol."})
	}
	return nil
}

// rolAjeno traduce el fallo de asignar un rol que no es de esta empresa.
func rolAjeno(err error, restriccion string) error {
	if sdk.EsReferencia(err, restriccion) {
		return sdk.ErrDatos(map[string]string{"roles": "Ese rol ya no existe. Recarga la página."})
	}
	return err
}

func (p *Plataforma) invitarMiembro(w http.ResponseWriter, r *http.Request, a anfitrion.Acceso) error {
	var d struct {
		Correo string   `json:"correo"`
		Roles  []string `json:"roles"`
	}
	if err := sdk.LeerJSON(w, r, &d); err != nil {
		return err
	}
	correo, ok := normalizarCorreo(d.Correo)
	if !ok {
		return sdk.ErrDatos(map[string]string{"correo": "Escribe un correo válido."})
	}
	if err := exigirRoles(d.Roles); err != nil {
		return err
	}
	if !p.limiteCorreos.permitir(a.Empresa.ID) {
		return &sdk.Error{Estado: 429, Codigo: "demasiadas_invitaciones", Mensaje: "Enviaron muchas invitaciones. Espera una hora y vuelve a probar."}
	}
	err := pgx.BeginFunc(r.Context(), p.bd, func(tx pgx.Tx) error {
		var ya bool
		if err := tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM plataforma.membresia m JOIN plataforma.usuario u ON u.id = m.usuario_id
			WHERE m.tenant_id = $1 AND u.correo = $2)`, a.Empresa.ID, correo).Scan(&ya); err != nil {
			return err
		}
		if ya {
			return sdk.ErrDatos(map[string]string{"correo": "Esta persona ya está en el equipo."})
		}
		return p.invitarEn(r.Context(), tx, invitacion{correo: correo, creadaPor: &a.Usuario.ID, tenant: &a.Empresa.ID, empresa: a.Empresa.Nombre, roles: d.Roles})
	})
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (p *Plataforma) anularInvitacion(w http.ResponseWriter, r *http.Request, a anfitrion.Acceso) error {
	id, err := idDeRuta(r)
	if err != nil {
		return err
	}
	return p.enEmpresa(w, r, a, "invitacion.anulada", id, func(ctx context.Context, tx pgx.Tx) error {
		return unaFila(tx.Exec(ctx, `UPDATE plataforma.invitacion SET vence_en = now()
			WHERE tenant_id = $1 AND id = $2 AND aceptada_en IS NULL AND vence_en > now()`, a.Empresa.ID, id))
	})
}

func (p *Plataforma) cambiarMiembro(w http.ResponseWriter, r *http.Request, a anfitrion.Acceso) error {
	id, err := idDeRuta(r)
	if err != nil {
		return err
	}
	var d struct {
		Roles []string `json:"roles"`
	}
	if err := sdk.LeerJSON(w, r, &d); err != nil {
		return err
	}
	if err := exigirRoles(d.Roles); err != nil {
		return err
	}
	return p.enEmpresa(w, r, a, "miembro.roles_cambiados", id, func(ctx context.Context, tx pgx.Tx) error {
		if err := unaFila(tx.Exec(ctx, `SELECT 1 FROM plataforma.membresia WHERE tenant_id = $1 AND usuario_id = $2`, a.Empresa.ID, id)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM plataforma.membresia_rol WHERE tenant_id = $1 AND usuario_id = $2`, a.Empresa.ID, id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO plataforma.membresia_rol (tenant_id, usuario_id, rol_id) SELECT DISTINCT $1::uuid, $2::uuid, unnest($3::uuid[])`, a.Empresa.ID, id, d.Roles)
		return rolAjeno(err, "membresia_rol_rol")
	})
}

func (p *Plataforma) quitarMiembro(w http.ResponseWriter, r *http.Request, a anfitrion.Acceso) error {
	id, err := idDeRuta(r)
	if err != nil {
		return err
	}
	return p.enEmpresa(w, r, a, "miembro.quitado", id, func(ctx context.Context, tx pgx.Tx) error {
		return unaFila(tx.Exec(ctx, `DELETE FROM plataforma.membresia WHERE tenant_id = $1 AND usuario_id = $2`, a.Empresa.ID, id))
	})
}

// guardarRol crea un rol, o lo cambia si la ruta trae un id.
func (p *Plataforma) guardarRol(w http.ResponseWriter, r *http.Request, a anfitrion.Acceso) error {
	var d struct {
		Nombre   string   `json:"nombre"`
		Permisos []string `json:"permisos"`
	}
	if err := sdk.LeerJSON(w, r, &d); err != nil {
		return err
	}
	campos := map[string]string{}
	if d.Nombre = strings.TrimSpace(d.Nombre); d.Nombre == "" || utf8.RuneCountInString(d.Nombre) > 60 {
		campos["nombre"] = "Escribe un nombre de hasta 60 letras."
	}
	// Quien administra ya tiene todos los permisos de los módulos activos.
	if len(d.Permisos) == 0 || slices.ContainsFunc(d.Permisos, func(x string) bool { return x == permisoEquipo || !a.Permisos[x] }) {
		campos["permisos"] = "Elige al menos un permiso de la lista."
	}
	if len(campos) > 0 {
		return sdk.ErrDatos(campos)
	}
	id, accion := "", "rol.creado"
	if r.PathValue("id") != "" {
		var err error
		if id, err = idDeRuta(r); err != nil {
			return err
		}
		accion = "rol.modificado"
	}
	return p.enEmpresa(w, r, a, accion, d.Nombre, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		if id == "" {
			err = tx.QueryRow(ctx, `INSERT INTO plataforma.rol (tenant_id, nombre) VALUES ($1, $2) RETURNING id::text`, a.Empresa.ID, d.Nombre).Scan(&id)
		} else {
			err = unaFila(tx.Exec(ctx, `UPDATE plataforma.rol SET nombre = $3 WHERE tenant_id = $1 AND id = $2 AND NOT administra`, a.Empresa.ID, id, d.Nombre))
		}
		if sdk.EsDuplicado(err, "rol_nombre") {
			return sdk.ErrDatos(map[string]string{"nombre": "Ya hay un rol con este nombre."})
		}
		if err != nil {
			return err
		}
		// Los permisos de módulos inactivos se conservan: vuelven a valer si
		// el módulo se reactiva.
		if _, err := tx.Exec(ctx, `DELETE FROM plataforma.rol_permiso rp WHERE tenant_id = $1 AND rol_id = $2
			AND split_part(permiso, '.', 1) IN (SELECT modulo FROM plataforma.tenant_modulo WHERE tenant_id = $1)`, a.Empresa.ID, id); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO plataforma.rol_permiso (tenant_id, rol_id, permiso) SELECT DISTINCT $1::uuid, $2::uuid, unnest($3::text[])`, a.Empresa.ID, id, d.Permisos)
		return err
	})
}

func (p *Plataforma) borrarRol(w http.ResponseWriter, r *http.Request, a anfitrion.Acceso) error {
	id, err := idDeRuta(r)
	if err != nil {
		return err
	}
	return p.enEmpresa(w, r, a, "rol.eliminado", id, func(ctx context.Context, tx pgx.Tx) error {
		err := unaFila(tx.Exec(ctx, `DELETE FROM plataforma.rol WHERE tenant_id = $1 AND id = $2 AND NOT administra`, a.Empresa.ID, id))
		if sdk.EsReferencia(err, "membresia_rol_rol") {
			return sdk.ErrConflicto("Hay personas con este rol. Asígnales otro antes de eliminarlo.")
		}
		return err
	})
}

// unaFila convierte "ninguna fila afectada" en 404.
func unaFila(r interface{ RowsAffected() int64 }, err error) error {
	if err == nil && r.RowsAffected() == 0 {
		return sdk.ErrNoEncontrado()
	}
	return err
}
