package plataforma

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"time"
	_ "time/tzdata" // la imagen no trae las zonas horarias

	"github.com/jackc/pgx/v5"

	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

// Lo que cada empresa gestiona de sí misma: sus datos, sus sistemas y su plan.
// Solo entra quien tiene el rol Administrador.

func (p *Plataforma) rutasEmpresa(poner func(string, func(http.ResponseWriter, *http.Request) error)) {
	const base = "/api/t/{empresa}/empresa"
	poner("GET "+base, p.conPermiso(permisoEmpresa, p.verEmpresa))
	poner("PUT "+base, p.conPermiso(permisoEmpresa, p.guardarEmpresa))
	poner("PUT "+base+"/sistemas", p.conPermiso(permisoEmpresa, p.elegirSistemas))
	poner("POST "+base+"/plan", p.conPermiso(permisoEmpresa, p.pedirPlan))
}

type sistema struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Activo bool   `json:"activo"`
	// Ofrecido indica que la empresa puede encenderlo y apagarlo sola.
	Ofrecido bool `json:"ofrecido"`
}

type respuestaEmpresa struct {
	Nombre     string    `json:"nombre"`
	Moneda     string    `json:"moneda"`
	Zona       string    `json:"zona"`
	Plan       string    `json:"plan"`
	PlanPedido *string   `json:"plan_pedido"`
	Vence      *string   `json:"vence"` // último día, AAAA-MM-DD
	Vencida    bool      `json:"vencida"`
	Uso        uso       `json:"uso"`
	Sistemas   []sistema `json:"sistemas"`
	Planes     []plan    `json:"planes"`
}

// ultimoDia es, en SQL, el último día del plan de la empresa t.
const ultimoDia = `to_char(t.vence_en AT TIME ZONE t.zona - interval '1 second', 'YYYY-MM-DD')`

func (p *Plataforma) verEmpresa(w http.ResponseWriter, r *http.Request, a anfitrion.Acceso) error {
	ctx := r.Context()
	e := respuestaEmpresa{Sistemas: []sistema{}}
	var l limites
	var personas, registros, movimientos int64
	if err := p.bd.QueryRow(ctx, `SELECT t.nombre, t.moneda, t.zona, t.plan, t.plan_pedido, `+ultimoDia+`, coalesce(t.vence_en <= now(), false), `+limitesDe+`, `+consumoDe+`
		FROM plataforma.tenant t JOIN plataforma.plan pl ON pl.id = t.plan WHERE t.id = $1`, a.Empresa.ID).
		Scan(&e.Nombre, &e.Moneda, &e.Zona, &e.Plan, &e.PlanPedido, &e.Vence, &e.Vencida, &l.Personas, &l.Registros, &l.Movimientos, &l.EspacioMB,
			&personas, &registros, &movimientos); err != nil {
		return err
	}
	e.Uso = p.usoDe(a.Empresa.ID, personas, registros, movimientos, l)
	oferta, err := p.oferta(ctx)
	if err != nil {
		return err
	}
	for _, m := range p.manifiestos {
		s := sistema{m.ID, m.Nombre, a.Modulos[m.ID], slices.Contains(oferta, moduloAdmin{m.ID, m.Nombre})}
		if s.Activo || s.Ofrecido {
			e.Sistemas = append(e.Sistemas, s)
		}
	}
	if e.Planes, err = p.planes(ctx); err != nil {
		return err
	}
	return anfitrion.JSON(w, 200, e)
}

// region es dónde trabaja la empresa: decide cómo se muestran montos y horas.
type region struct {
	Moneda string `json:"moneda"`
	Zona   string `json:"zona"`
}

var reMoneda = regexp.MustCompile(`^[A-Z]{3}$`)

func (r region) revisar(campos map[string]string) {
	if !reMoneda.MatchString(r.Moneda) {
		campos["moneda"] = "Elige una moneda."
	}
	if _, err := time.LoadLocation(r.Zona); err != nil || r.Zona == "" || r.Zona == "Local" {
		campos["zona"] = "Elige una zona horaria."
	}
}

func (p *Plataforma) guardarEmpresa(w http.ResponseWriter, r *http.Request, a anfitrion.Acceso) error {
	var d struct {
		Nombre string `json:"nombre"`
		region
	}
	if err := sdk.LeerJSON(w, r, &d); err != nil {
		return err
	}
	campos := map[string]string{}
	var ok bool
	if d.Nombre, ok = nombreEmpresa(d.Nombre); !ok {
		campos["nombre"] = errNombreEmpresa
	}
	if d.revisar(campos); len(campos) > 0 {
		return sdk.ErrDatos(campos)
	}
	return p.enEmpresa(w, r, a, "empresa.modificada", a.Empresa.ID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE plataforma.tenant SET nombre = $2, moneda = $3, zona = $4 WHERE id = $1`, a.Empresa.ID, d.Nombre, d.Moneda, d.Zona)
		return err
	})
}

// elegirSistemas enciende y apaga entre los ofrecidos. Los que puso el super
// admin no se tocan.
func (p *Plataforma) elegirSistemas(w http.ResponseWriter, r *http.Request, a anfitrion.Acceso) error {
	var d struct {
		Modulos []string `json:"modulos"`
	}
	if err := sdk.LeerJSON(w, r, &d); err != nil {
		return err
	}
	oferta, err := p.oferta(r.Context())
	if err != nil {
		return err
	}
	quedan := []string{}
	for m := range a.Modulos {
		if !slices.ContainsFunc(oferta, func(x moduloAdmin) bool { return x.ID == m }) {
			quedan = append(quedan, m)
		}
	}
	for _, m := range oferta {
		if slices.Contains(d.Modulos, m.ID) {
			quedan = append(quedan, m.ID)
		}
	}
	if len(quedan) == 0 {
		return sdk.ErrDatos(map[string]string{"modulos": "Deja al menos un sistema encendido."})
	}
	return p.enEmpresa(w, r, a, "empresa.sistemas_elegidos", a.Empresa.ID, func(ctx context.Context, tx pgx.Tx) error {
		return p.ajustarModulos(ctx, tx, &a.Usuario.ID, a.Empresa.ID, quedan)
	})
}

// pedirPlan avisa al super admin, que lo activa. No cobra nada.
func (p *Plataforma) pedirPlan(w http.ResponseWriter, r *http.Request, a anfitrion.Acceso) error {
	var d struct {
		Plan string `json:"plan"`
	}
	if err := sdk.LeerJSON(w, r, &d); err != nil {
		return err
	}
	return p.enEmpresa(w, r, a, "plan.pedido", d.Plan, func(ctx context.Context, tx pgx.Tx) error {
		// Nadie vuelve a la demo por su cuenta.
		return unaFila(tx.Exec(ctx, `UPDATE plataforma.tenant t SET plan_pedido = pl.id FROM plataforma.plan pl
			WHERE t.id = $1 AND pl.id = $2 AND pl.id <> $3 AND pl.id <> t.plan`, a.Empresa.ID, d.Plan, planDemo))
	})
}
