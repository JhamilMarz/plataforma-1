package plataforma

import (
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

// El panel del super admin: empresas, módulos, personas y actividad. No
// muestra datos de los negocios. Para verlos hay que abrir un acceso de
// soporte, que es temporal, de solo lectura y queda registrado.

const duraSoporte = time.Hour

var errSoloLectura error = &sdk.Error{Estado: 403, Codigo: "solo_lectura", Mensaje: "El acceso de soporte es de solo lectura."}

func (p *Plataforma) rutasAdministracion(poner func(string, func(http.ResponseWriter, *http.Request) error)) {
	super := func(f func(http.ResponseWriter, *http.Request, *sesion) error) func(http.ResponseWriter, *http.Request) error {
		return func(w http.ResponseWriter, r *http.Request) error {
			s, err := p.sesionDe(r)
			if err != nil {
				return err
			}
			if !s.SuperAdmin || !s.DobleFactor {
				return anfitrion.ErrSinAcceso
			}
			return f(w, r, s)
		}
	}
	poner("GET /api/admin/empresas", super(p.listarEmpresas))
	poner("POST /api/admin/empresas", super(p.crearEmpresa))
	poner("PUT /api/admin/empresas/{id}", super(p.cambiarEmpresa))
	poner("POST /api/admin/empresas/{id}/administrador", super(p.invitarAdministrador))
	poner("POST /api/admin/empresas/{id}/soporte", super(p.abrirSoporte))
	poner("DELETE /api/admin/empresas/{id}/soporte", super(p.cerrarSoporte))
	poner("PUT /api/admin/planes/{id}", super(p.cambiarPlan))
	poner("PUT /api/admin/oferta", super(p.cambiarOferta))
	poner("GET /api/admin/personas", super(p.listarPersonas))
	poner("PUT /api/admin/personas/{id}", super(p.cambiarPersona))
	poner("GET /api/admin/actividad", super(p.listarActividad))
}

type empresaAdmin struct {
	ID      string     `json:"id"`
	Slug    string     `json:"slug"`
	Nombre  string     `json:"nombre"`
	Activa  bool       `json:"activa"`
	Modulos []string   `json:"modulos"`
	Soporte *time.Time `json:"soporte"` // hasta cuándo tengo acceso

	Plan       string  `json:"plan"`
	PlanPedido *string `json:"plan_pedido"`
	Vence      *string `json:"vence"` // último día, AAAA-MM-DD
	Vencida    bool    `json:"vencida"`
	// Acordado son los límites propios de esta empresa. nil es el de su plan.
	Acordado limites `json:"acordado"`
	Uso      uso     `json:"uso"`
}

type moduloAdmin struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}

func (p *Plataforma) listarEmpresas(w http.ResponseWriter, r *http.Request, s *sesion) error {
	rs, err := p.bd.Query(r.Context(), `
		SELECT t.id::text, t.slug, t.nombre, t.activa,
		  ARRAY(SELECT modulo FROM plataforma.tenant_modulo m WHERE m.tenant_id = t.id ORDER BY 1),
		  (SELECT max(hasta) FROM plataforma.soporte x WHERE x.tenant_id = t.id AND x.usuario_id = $1 AND x.hasta > now()),
		  t.plan, t.plan_pedido, `+ultimoDia+`, coalesce(t.vence_en <= now(), false),
		  t.personas, t.registros, t.movimientos, t.espacio_mb, `+limitesDe+`, `+consumoDe+`
		FROM plataforma.tenant t JOIN plataforma.plan pl ON pl.id = t.plan ORDER BY t.nombre, t.id`, s.UsuarioID)
	if err != nil {
		return err
	}
	es, err := pgx.CollectRows(rs, func(f pgx.CollectableRow) (e empresaAdmin, err error) {
		var l limites
		var personas, registros, movimientos int64
		err = f.Scan(&e.ID, &e.Slug, &e.Nombre, &e.Activa, &e.Modulos, &e.Soporte, &e.Plan, &e.PlanPedido, &e.Vence, &e.Vencida,
			&e.Acordado.Personas, &e.Acordado.Registros, &e.Acordado.Movimientos, &e.Acordado.EspacioMB,
			&l.Personas, &l.Registros, &l.Movimientos, &l.EspacioMB, &personas, &registros, &movimientos)
		e.Uso = p.usoDe(e.ID, personas, registros, movimientos, l)
		return e, err
	})
	if err != nil {
		return err
	}
	if es == nil {
		es = []empresaAdmin{}
	}
	ms := []moduloAdmin{}
	for _, m := range p.manifiestos {
		ms = append(ms, moduloAdmin{m.ID, m.Nombre})
	}
	return anfitrion.JSON(w, 200, map[string]any{"empresas": es, "modulos": ms})
}

func (p *Plataforma) crearEmpresa(w http.ResponseWriter, r *http.Request, s *sesion) error {
	var d EmpresaNueva
	if err := sdk.LeerJSON(w, r, &d); err != nil {
		return err
	}
	id, err := p.CrearEmpresa(r.Context(), &s.UsuarioID, d)
	if err != nil {
		return err
	}
	return anfitrion.JSON(w, 201, map[string]string{"id": id})
}

type entradaEmpresa struct {
	Nombre  string   `json:"nombre"`
	Activa  bool     `json:"activa"`
	Modulos []string `json:"modulos"`
	Plan    string   `json:"plan"`
	// Vence es el último día, AAAA-MM-DD. Vacío no vence, salvo la demo, que
	// toma la duración del plan.
	Vence    string  `json:"vence"`
	Acordado limites `json:"acordado"`
}

// cambiarEmpresa deja la empresa como indica d. Apagar la empresa o un módulo
// quita el acceso al instante y conserva los datos.
func (p *Plataforma) cambiarEmpresa(w http.ResponseWriter, r *http.Request, s *sesion) error {
	ctx := r.Context()
	id, err := idDeRuta(r)
	if err != nil {
		return err
	}
	var d entradaEmpresa
	if err := sdk.LeerJSON(w, r, &d); err != nil {
		return err
	}
	var ok bool
	if d.Nombre, ok = nombreEmpresa(d.Nombre); !ok {
		return sdk.ErrDatos(map[string]string{"nombre": errNombreEmpresa})
	}
	if _, err := time.Parse(time.DateOnly, d.Vence); d.Vence != "" && err != nil {
		return sdk.ErrDatos(map[string]string{"vence": "Elige una fecha."})
	}
	if !d.Acordado.valido() {
		return sdk.ErrDatos(map[string]string{"limites": errLimites})
	}
	err = pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) error {
		var antes entradaEmpresa
		if err := tx.QueryRow(ctx, `SELECT nombre, activa, plan
			FROM plataforma.tenant t WHERE id = $1 FOR UPDATE`, id).Scan(&antes.Nombre, &antes.Activa, &antes.Plan); err == pgx.ErrNoRows {
			return sdk.ErrNoEncontrado()
		} else if err != nil {
			return err
		}
		anotar := func(accion, objeto string) error {
			return auditar(ctx, tx, evento{usuario: &s.UsuarioID, tenant: &id, accion: accion, objeto: objeto})
		}
		// El pedido de la empresa se da por atendido al cambiar su plan.
		r, err := tx.Exec(ctx, `UPDATE plataforma.tenant t SET nombre = $2, activa = $3, plan = pl.id,
			  plan_pedido = CASE WHEN t.plan = pl.id THEN t.plan_pedido END,
			  vence_en = CASE WHEN $5 = '' THEN `+venceTras("pl.dias", "t.zona")+` ELSE (nullif($5, '')::date + 1)::timestamp AT TIME ZONE t.zona END,
			  personas = $6, registros = $7, movimientos = $8, espacio_mb = $9
			FROM plataforma.plan pl WHERE t.id = $1 AND pl.id = $4`, id, d.Nombre, d.Activa, d.Plan, d.Vence,
			d.Acordado.Personas, d.Acordado.Registros, d.Acordado.Movimientos, d.Acordado.EspacioMB)
		if err != nil {
			return err
		}
		if r.RowsAffected() == 0 {
			return errPlan
		}
		if d.Plan != antes.Plan {
			if err := anotar("empresa.plan_cambiado", d.Plan); err != nil {
				return err
			}
		}
		if d.Nombre != antes.Nombre {
			if err := anotar("empresa.renombrada", id); err != nil {
				return err
			}
		}
		if d.Activa != antes.Activa {
			accion := "empresa.apagada"
			if d.Activa {
				accion = "empresa.encendida"
			}
			if err := anotar(accion, id); err != nil {
				return err
			}
		}
		return p.ajustarModulos(ctx, tx, &s.UsuarioID, id, d.Modulos)
	})
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// invitarAdministrador sirve si la primera invitación venció, o si nadie de
// la empresa puede entrar.
func (p *Plataforma) invitarAdministrador(w http.ResponseWriter, r *http.Request, s *sesion) error {
	id, err := idDeRuta(r)
	if err != nil {
		return err
	}
	var d struct {
		Correo string `json:"correo"`
	}
	if err := sdk.LeerJSON(w, r, &d); err != nil {
		return err
	}
	correo, ok := normalizarCorreo(d.Correo)
	if !ok {
		return sdk.ErrDatos(map[string]string{"correo": "Escribe un correo válido."})
	}
	return pgxVacio(w, pgx.BeginFunc(r.Context(), p.bd, func(tx pgx.Tx) error {
		var nombre, rol string
		if err := tx.QueryRow(r.Context(), `SELECT t.nombre, r.id::text FROM plataforma.tenant t JOIN plataforma.rol r ON r.tenant_id = t.id AND r.administra
			WHERE t.id = $1`, id).Scan(&nombre, &rol); err == pgx.ErrNoRows {
			return sdk.ErrNoEncontrado()
		} else if err != nil {
			return err
		}
		return p.invitarEn(r.Context(), tx, invitacion{correo: correo, creadaPor: &s.UsuarioID, tenant: &id, empresa: nombre, roles: []string{rol}})
	}))
}

func pgxVacio(w http.ResponseWriter, err error) error {
	if err == nil {
		w.WriteHeader(http.StatusNoContent)
	}
	return err
}

func (p *Plataforma) abrirSoporte(w http.ResponseWriter, r *http.Request, s *sesion) error {
	ctx := r.Context()
	id, err := idDeRuta(r)
	if err != nil {
		return err
	}
	var d struct {
		Motivo string `json:"motivo"`
	}
	if err := sdk.LeerJSON(w, r, &d); err != nil {
		return err
	}
	d.Motivo = strings.TrimSpace(d.Motivo)
	if n := utf8.RuneCountInString(d.Motivo); n < 5 || n > 200 {
		return sdk.ErrDatos(map[string]string{"motivo": "Explica el motivo, en 5 a 200 letras. La empresa lo verá."})
	}
	return pgxVacio(w, pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) error {
		// Uno nuevo reemplaza al que estuviera abierto.
		if _, err := tx.Exec(ctx, `UPDATE plataforma.soporte SET hasta = now() WHERE tenant_id = $1 AND usuario_id = $2 AND hasta > now()`, id, s.UsuarioID); err != nil {
			return err
		}
		if err := unaFila(tx.Exec(ctx, `INSERT INTO plataforma.soporte (tenant_id, usuario_id, motivo, hasta)
			SELECT id, $2, $3, now() + $4::interval FROM plataforma.tenant WHERE id = $1`, id, s.UsuarioID, d.Motivo, duraSoporte)); err != nil {
			return err
		}
		return auditar(ctx, tx, evento{usuario: &s.UsuarioID, tenant: &id, accion: "soporte.abierto", objeto: id})
	}))
}

func (p *Plataforma) cerrarSoporte(w http.ResponseWriter, r *http.Request, s *sesion) error {
	ctx := r.Context()
	id, err := idDeRuta(r)
	if err != nil {
		return err
	}
	return pgxVacio(w, pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) error {
		if err := unaFila(tx.Exec(ctx, `UPDATE plataforma.soporte SET hasta = now() WHERE tenant_id = $1 AND usuario_id = $2 AND hasta > now()`, id, s.UsuarioID)); err != nil {
			return err
		}
		return auditar(ctx, tx, evento{usuario: &s.UsuarioID, tenant: &id, accion: "soporte.cerrado", objeto: id})
	}))
}

type personaAdmin struct {
	ID         string   `json:"id"`
	Nombre     string   `json:"nombre"`
	Correo     string   `json:"correo"`
	Activo     bool     `json:"activo"`
	SuperAdmin bool     `json:"super_admin"`
	Empresas   []string `json:"empresas"`
}

func (p *Plataforma) listarPersonas(w http.ResponseWriter, r *http.Request, _ *sesion) error {
	cur, err := sdk.LeerCursor(r)
	if err != nil {
		return err
	}
	ps, err := filas[personaAdmin](r.Context(), p.bd, `
		SELECT id::text, nombre, correo, activo, super_admin,
		  ARRAY(SELECT t.nombre FROM plataforma.membresia m JOIN plataforma.tenant t ON t.id = m.tenant_id WHERE m.usuario_id = u.id ORDER BY 1)
		FROM plataforma.usuario u
		WHERE ($1::uuid IS NULL OR id < $1::uuid)
		  AND ($2 = '' OR strpos(lower(nombre), lower($2)) > 0 OR strpos(correo, lower($2)) > 0)
		ORDER BY id DESC LIMIT $3`, cur.Despues, strings.TrimSpace(r.URL.Query().Get("q")), cur.Limite+1)
	if err != nil {
		return err
	}
	return anfitrion.JSON(w, 200, sdk.NuevaPagina(ps, cur, func(x personaAdmin) string { return x.ID }))
}

// cambiarPersona enciende o apaga una cuenta en toda la plataforma.
func (p *Plataforma) cambiarPersona(w http.ResponseWriter, r *http.Request, s *sesion) error {
	ctx := r.Context()
	id, err := idDeRuta(r)
	if err != nil {
		return err
	}
	var d struct {
		Activo bool `json:"activo"`
	}
	if err := sdk.LeerJSON(w, r, &d); err != nil {
		return err
	}
	if id == s.UsuarioID {
		return sdk.ErrConflicto("No puedes apagar tu propia cuenta.")
	}
	accion := "persona.apagada"
	if d.Activo {
		accion = "persona.encendida"
	}
	var abiertas [][]byte
	err = pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) error {
		if err := unaFila(tx.Exec(ctx, `UPDATE plataforma.usuario SET activo = $2 WHERE id = $1`, id, d.Activo)); err != nil {
			return err
		}
		if err := auditar(ctx, tx, evento{usuario: &s.UsuarioID, accion: accion, objeto: id}); err != nil || d.Activo {
			return err
		}
		return tx.QueryRow(ctx, `SELECT ARRAY(SELECT huella FROM plataforma.sesion WHERE usuario_id = $1)`, id).Scan(&abiertas)
	})
	if err != nil {
		return err
	}
	for _, h := range abiertas {
		if err := p.cerrarSesion(ctx, h); err != nil {
			return err
		}
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

type actividad struct {
	ID       string    `json:"id"`
	CreadoEn time.Time `json:"creado_en"`
	Accion   string    `json:"accion"`
	Persona  string    `json:"persona"` // "" si se hizo desde la terminal
	Empresa  string    `json:"empresa"`
	Detalle  string    `json:"detalle"`
}

func (p *Plataforma) listarActividad(w http.ResponseWriter, r *http.Request, _ *sesion) error {
	cur, err := sdk.LeerCursor(r)
	if err != nil {
		return err
	}
	as, err := filas[actividad](r.Context(), p.bd, `
		SELECT a.id::text, a.creado_en, a.accion, coalesce(u.nombre, ''), coalesce(t.nombre, ''),
		  coalesce(CASE split_part(a.accion, '.', 1)
		    WHEN 'invitacion' THEN (SELECT correo FROM plataforma.invitacion i WHERE i.id::text = a.objeto)
		    WHEN 'miembro' THEN (SELECT nombre FROM plataforma.usuario x WHERE x.id::text = a.objeto)
		    WHEN 'persona' THEN (SELECT nombre FROM plataforma.usuario x WHERE x.id::text = a.objeto)
		    WHEN 'modulo' THEN a.objeto
		    WHEN 'plan' THEN (SELECT nombre FROM plataforma.plan x WHERE x.id = a.objeto)
		    WHEN 'empresa' THEN CASE WHEN a.accion = 'empresa.plan_cambiado' THEN (SELECT nombre FROM plataforma.plan x WHERE x.id = a.objeto) END
		    WHEN 'rol' THEN CASE WHEN a.accion <> 'rol.eliminado' THEN a.objeto END
		  END, '')
		FROM plataforma.auditoria a LEFT JOIN plataforma.usuario u ON u.id = a.usuario_id LEFT JOIN plataforma.tenant t ON t.id = a.tenant_id
		WHERE $1::uuid IS NULL OR a.id < $1::uuid
		ORDER BY a.id DESC LIMIT $2`, cur.Despues, cur.Limite+1)
	if err != nil {
		return err
	}
	return anfitrion.JSON(w, 200, sdk.NuevaPagina(as, cur, func(x actividad) string { return x.ID }))
}
