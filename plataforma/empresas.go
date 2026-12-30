package plataforma

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

// Permisos de la propia plataforma. Ningún módulo puede declararlos, porque
// "plataforma" es un id reservado.
const (
	// permisoEquipo deja invitar personas y darles roles. Se puede dar a otros
	// roles, por ejemplo a quien dirige una sucursal. Ver alcanza.
	permisoEquipo = "plataforma.equipo"
	// permisoEmpresa es crear roles y gestionar la empresa y su plan. Solo lo
	// tiene el rol Administrador.
	permisoEmpresa = "plataforma.empresa"
)

const rolAdministrador = "Administrador"

// Resolver implementa anfitrion.Identidad: qué puede hacer quien hace la
// petición en esa empresa. Lo recuerda unos minutos (ver memoria), sin demorar
// el efecto de quitar un acceso.
func (p *Plataforma) Resolver(r *http.Request, slug string) (anfitrion.Acceso, error) {
	s, err := p.sesionDe(r)
	if err != nil {
		return anfitrion.Acceso{}, err
	}
	a, ok, version := p.memoria.acceso(s.huella, slug)
	if ok {
		return a, nil
	}
	a = anfitrion.Acceso{Usuario: sdk.Usuario{ID: s.UsuarioID, Nombre: s.Nombre}, Modulos: map[string]bool{}, Permisos: map[string]bool{}}
	var modulos, permisos []string
	var administra bool
	var vence *time.Time
	var plan string
	var l limites
	var personas, registros, movimientos int64
	err = p.bd.QueryRow(r.Context(), `
		SELECT t.id::text, t.slug, t.nombre, t.moneda, t.zona,
		  ARRAY(SELECT modulo FROM plataforma.tenant_modulo x WHERE x.tenant_id = t.id),
		  ARRAY(SELECT permiso FROM plataforma.membresia_rol mr JOIN plataforma.rol_permiso USING (tenant_id, rol_id)
		        WHERE mr.tenant_id = t.id AND mr.usuario_id = m.usuario_id),
		  EXISTS (SELECT 1 FROM plataforma.membresia_rol mr JOIN plataforma.rol r ON (r.tenant_id, r.id) = (mr.tenant_id, mr.rol_id)
		        WHERE mr.tenant_id = t.id AND mr.usuario_id = m.usuario_id AND r.administra),
		  t.vence_en, pl.nombre, `+limitesDe+`, `+consumoDe+`
		FROM plataforma.tenant t JOIN plataforma.plan pl ON pl.id = t.plan JOIN plataforma.membresia m ON m.tenant_id = t.id
		WHERE t.slug = $1 AND m.usuario_id = $2 AND t.activa`, slug, s.UsuarioID).
		Scan(&a.Empresa.ID, &a.Empresa.Slug, &a.Empresa.Nombre, &a.Empresa.Moneda, &a.Empresa.Zona, &modulos, &permisos, &administra,
			&vence, &plan, &l.Personas, &l.Registros, &l.Movimientos, &l.EspacioMB, &personas, &registros, &movimientos)
	if errors.Is(err, pgx.ErrNoRows) {
		return p.resolverSoporte(r, slug, s, a)
	}
	if err != nil {
		return a, err
	}
	for _, m := range modulos {
		a.Modulos[m] = true
	}
	for _, x := range permisos {
		a.Permisos[x] = true
	}
	if administra {
		a.Permisos[permisoEquipo], a.Permisos[permisoEmpresa] = true, true
		p.todosLosPermisos(a)
	}
	if vence != nil {
		a.VenceEn = *vence
	}
	a.Topes = l.topes()
	zona, err := time.LoadLocation(a.Empresa.Zona)
	if err != nil {
		zona = time.UTC
	}
	a.Avisos = avisoPlan(plan, a, administra, p.usoDe(a.Empresa.ID, personas, registros, movimientos, l), zona)
	p.memoria.guardarAcceso(s.huella, slug, a, version)
	return a, nil
}

// Equipo implementa anfitrion.Identidad: quiénes tienen un permiso de un módulo.
func (p *Plataforma) Equipo(ctx context.Context, e sdk.Empresa, permiso string) ([]sdk.Usuario, error) {
	return filas[sdk.Usuario](ctx, p.bd, `SELECT u.id::text, u.nombre FROM plataforma.membresia m JOIN plataforma.usuario u ON u.id = m.usuario_id
		WHERE m.tenant_id = $1 AND u.activo AND EXISTS (
		  SELECT 1 FROM plataforma.membresia_rol mr JOIN plataforma.rol r ON (r.tenant_id, r.id) = (mr.tenant_id, mr.rol_id)
		  WHERE (mr.tenant_id, mr.usuario_id) = (m.tenant_id, m.usuario_id) AND (r.administra OR EXISTS (
		    SELECT 1 FROM plataforma.rol_permiso rp WHERE (rp.tenant_id, rp.rol_id) = (r.tenant_id, r.id) AND rp.permiso = $2)))
		ORDER BY u.nombre, u.id`, e.ID, permiso)
}

// todosLosPermisos agrega los de cada módulo activo.
func (p *Plataforma) todosLosPermisos(a anfitrion.Acceso) {
	for _, m := range p.manifiestos {
		for x := range m.Permisos {
			if a.Modulos[m.ID] {
				a.Permisos[x] = true
			}
		}
	}
}

// resolverSoporte deja ver, sin cambiar nada, a un super admin que abrió un
// acceso temporal a esa empresa.
func (p *Plataforma) resolverSoporte(r *http.Request, slug string, s *sesion, a anfitrion.Acceso) (anfitrion.Acceso, error) {
	if !s.SuperAdmin || !s.DobleFactor {
		return a, anfitrion.ErrSinAcceso
	}
	var modulos []string
	err := p.bd.QueryRow(r.Context(), `
		SELECT t.id::text, t.slug, t.nombre, t.moneda, t.zona, ARRAY(SELECT modulo FROM plataforma.tenant_modulo m WHERE m.tenant_id = t.id)
		FROM plataforma.tenant t WHERE t.slug = $1
		  AND EXISTS (SELECT 1 FROM plataforma.soporte x WHERE x.tenant_id = t.id AND x.usuario_id = $2 AND x.hasta > now())`, slug, s.UsuarioID).
		Scan(&a.Empresa.ID, &a.Empresa.Slug, &a.Empresa.Nombre, &a.Empresa.Moneda, &a.Empresa.Zona, &modulos)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, anfitrion.ErrSinAcceso
	}
	if err != nil {
		return a, err
	}
	if r.Method != http.MethodGet {
		return a, errSoloLectura
	}
	for _, m := range modulos {
		a.Modulos[m] = true
	}
	p.todosLosPermisos(a)
	return a, nil
}

// Empresa nueva, con sus módulos y quién la administrará.
type EmpresaNueva struct {
	Slug          string   `json:"slug"`
	Nombre        string   `json:"nombre"`
	Modulos       []string `json:"modulos"`
	Administrador string   `json:"administrador"` // correo
	Plan          string   `json:"plan"`          // sin límites si va vacío
}

const errNombreEmpresa = "Escribe un nombre de hasta 80 letras."

func nombreEmpresa(v string) (string, bool) {
	v = strings.TrimSpace(v)
	return v, v != "" && utf8.RuneCountInString(v) <= 80 && !strings.ContainsAny(v, "\r\n")
}

var reSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// CrearEmpresa la registra e invita a su primer administrador, todo o nada.
func (p *Plataforma) CrearEmpresa(ctx context.Context, quien *string, e EmpresaNueva) (id string, err error) {
	campos := map[string]string{}
	var bien bool
	if e.Nombre, bien = nombreEmpresa(e.Nombre); !bien {
		campos["nombre"] = errNombreEmpresa
	}
	if !reSlug.MatchString(e.Slug) || len(e.Slug) < 2 || len(e.Slug) > 40 {
		campos["slug"] = "Usa de 2 a 40 letras minúsculas, números y guiones, por ejemplo clinica-sur."
	}
	correo, ok := normalizarCorreo(e.Administrador)
	if !ok {
		campos["administrador"] = "Escribe un correo válido."
	}
	if len(campos) > 0 {
		return "", sdk.ErrDatos(campos)
	}
	if e.Plan == "" {
		e.Plan = planMedida
	}
	err = pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `INSERT INTO plataforma.tenant AS t (slug, nombre, plan, vence_en)
			SELECT $1, $2, pl.id, `+venceTras("pl.dias", "'America/La_Paz'")+` FROM plataforma.plan pl WHERE pl.id = $3 RETURNING id::text`, e.Slug, e.Nombre, e.Plan).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return errPlan
		}
		if sdk.EsDuplicado(err, "tenant_slug") {
			return sdk.ErrDatos(map[string]string{"slug": "Ya hay una empresa con esta dirección."})
		}
		if err != nil {
			return err
		}
		rol, err := p.equipar(ctx, tx, quien, id, e.Modulos)
		if err != nil {
			return err
		}
		return p.invitarEn(ctx, tx, invitacion{correo: correo, creadaPor: quien, tenant: &id, empresa: e.Nombre, roles: []string{rol}})
	})
	return id, err
}

var errPlan = sdk.ErrDatos(map[string]string{"plan": "Elige un plan de la lista."})

// equipar da a una empresa recién creada su rol Administrador, que devuelve, y
// sus módulos.
func (p *Plataforma) equipar(ctx context.Context, tx pgx.Tx, quien *string, tenant string, modulos []string) (rol string, err error) {
	if err := tx.QueryRow(ctx, `INSERT INTO plataforma.rol (tenant_id, nombre, administra) VALUES ($1, $2, true) RETURNING id::text`, tenant, rolAdministrador).Scan(&rol); err != nil {
		return "", err
	}
	if err := auditar(ctx, tx, evento{usuario: quien, tenant: &tenant, accion: "empresa.creada", objeto: tenant}); err != nil {
		return "", err
	}
	return rol, p.ajustarModulos(ctx, tx, quien, tenant, modulos)
}

// ajustarModulos deja encendidos solo esos. Apagar uno conserva sus datos.
func (p *Plataforma) ajustarModulos(ctx context.Context, tx pgx.Tx, quien *string, tenant string, modulos []string) error {
	if err := p.existen(modulos); err != nil {
		return err
	}
	rs, err := tx.Query(ctx, `DELETE FROM plataforma.tenant_modulo WHERE tenant_id = $1 AND modulo <> ALL (coalesce($2::text[], '{}')) RETURNING modulo`, tenant, modulos)
	if err != nil {
		return err
	}
	apagados, err := pgx.CollectRows(rs, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, m := range apagados {
		if err := auditar(ctx, tx, evento{usuario: quien, tenant: &tenant, accion: "modulo.apagado", objeto: m}); err != nil {
			return err
		}
	}
	for _, m := range modulos {
		if err := p.activarModulo(ctx, tx, quien, tenant, m); err != nil {
			return err
		}
	}
	return nil
}

// activarModulo da acceso a un módulo y crea los roles que este sugiere. Al
// reactivarlo, conserva los datos y los roles que ya había.
func (p *Plataforma) activarModulo(ctx context.Context, tx pgx.Tx, quien *string, tenant, modulo string) error {
	m := p.manifiestos[slices.IndexFunc(p.manifiestos, func(m sdk.Manifiesto) bool { return m.ID == modulo })]
	r, err := tx.Exec(ctx, `INSERT INTO plataforma.tenant_modulo (tenant_id, modulo) VALUES ($1, $2) ON CONFLICT DO NOTHING`, tenant, modulo)
	if err != nil || r.RowsAffected() == 0 {
		return err
	}
	for _, nombre := range slices.Sorted(maps.Keys(m.RolesSugeridos)) {
		if _, err := tx.Exec(ctx, `
			WITH r AS (INSERT INTO plataforma.rol (tenant_id, nombre) VALUES ($1, $2) ON CONFLICT DO NOTHING RETURNING tenant_id, id)
			INSERT INTO plataforma.rol_permiso (tenant_id, rol_id, permiso) SELECT tenant_id, id, unnest($3::text[]) FROM r`,
			tenant, m.Nombre+": "+nombre, m.RolesSugeridos[nombre]); err != nil {
			return err
		}
	}
	return auditar(ctx, tx, evento{usuario: quien, tenant: &tenant, accion: "modulo.activado", objeto: modulo})
}
