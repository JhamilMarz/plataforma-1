package plataforma

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

// Los planes limitan cuánto usa cada empresa. Son datos, no código: sus
// cantidades se cambian en el panel. El SDK cuenta los registros y movimientos,
// el almacén los archivos, y aquí se cuentan las personas.

const (
	planDemo   = "demo"
	planMedida = "medida"
	// Desde este porcentaje se avisa a quien administra la empresa.
	porcentajeAviso = 80
)

// limites de un plan o de una empresa. nil es sin límite.
type limites struct {
	Personas    *int64 `json:"personas"`
	Registros   *int64 `json:"registros"`
	Movimientos *int64 `json:"movimientos"`
	EspacioMB   *int64 `json:"espacio_mb"`
}

func (l limites) valido() bool {
	return !slices.ContainsFunc([]*int64{l.Personas, l.Registros, l.Movimientos, l.EspacioMB}, func(x *int64) bool {
		return x != nil && (*x < 1 || *x > 1e12)
	})
}

func (l limites) topes() sdk.Topes {
	t := sdk.Topes{Registros: l.Registros, Movimientos: l.Movimientos}
	if l.EspacioMB != nil {
		b := *l.EspacioMB << 20
		t.Espacio = &b
	}
	return t
}

type plan struct {
	ID      string `json:"id"`
	Nombre  string `json:"nombre"`
	Detalle string `json:"detalle"`
	Dias    *int   `json:"dias"`
	limites
}

func (p *Plataforma) planes(ctx context.Context) ([]plan, error) {
	rs, err := p.bd.Query(ctx, `SELECT id, nombre, detalle, dias, personas, registros, movimientos, espacio_mb FROM plataforma.plan ORDER BY orden`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rs, func(f pgx.CollectableRow) (x plan, err error) {
		return x, f.Scan(&x.ID, &x.Nombre, &x.Detalle, &x.Dias, &x.Personas, &x.Registros, &x.Movimientos, &x.EspacioMB)
	})
}

// limitesDe son, en SQL, los que valen para la empresa t con el plan pl: lo
// acordado con ella o, si no hay, lo de su plan.
const limitesDe = `coalesce(t.personas, pl.personas), coalesce(t.registros, pl.registros), coalesce(t.movimientos, pl.movimientos), coalesce(t.espacio_mb, pl.espacio_mb)`

// consumoDe es, en SQL, lo que usa la empresa t. Una invitación pendiente ocupa
// un lugar, salvo la de quien ya está.
const consumoDe = `(SELECT count(*) FROM (
	    SELECT u.correo FROM plataforma.membresia m JOIN plataforma.usuario u ON u.id = m.usuario_id WHERE m.tenant_id = t.id
	    UNION SELECT i.correo FROM plataforma.invitacion i WHERE i.tenant_id = t.id AND i.aceptada_en IS NULL AND i.vence_en > now()) x),
	  (SELECT coalesce(sum(c.registros), 0)::bigint FROM sdk.consumo c WHERE c.tenant_id = t.id),
	  (SELECT coalesce(sum(c.movimientos), 0)::bigint FROM sdk.consumo c WHERE c.tenant_id = t.id AND c.mes = ` + sdk.MesActual + `)`

type medida struct {
	ID     string `json:"id"` // personas, registros, movimientos o espacio_mb
	Usado  int64  `json:"usado"`
	Limite *int64 `json:"limite"`
}

// uso de una empresa. El orden es el de las pantallas.
type uso []medida

func (p *Plataforma) usoDe(tenant string, personas, registros, movimientos int64, l limites) uso {
	mb := (p.archivos.Usado(tenant) + 1<<20 - 1) >> 20
	return uso{{"personas", personas, l.Personas}, {"registros", registros, l.Registros},
		{"movimientos", movimientos, l.Movimientos}, {"espacio_mb", mb, l.EspacioMB}}
}

// porcentaje es el de lo más cercano a su límite.
func (u uso) porcentaje() (mayor int) {
	for _, m := range u {
		if m.Limite != nil {
			mayor = max(mayor, int(min(math.Floor(float64(m.Usado)*100/float64(*m.Limite)), 999)))
		}
	}
	return mayor
}

// avisoPlan es lo más importante que hay que saber del plan, para la barra.
func avisoPlan(nombre string, a anfitrion.Acceso, administra bool, u uso, zona *time.Location) []string {
	switch pct := u.porcentaje(); {
	case a.Vencida():
		return []string{"Solo lectura: terminó el plan"}
	case !administra:
	case pct >= porcentajeAviso:
		return []string{fmt.Sprintf("Plan al %d %%", pct)}
	case !a.VenceEn.IsZero():
		if d := diasHasta(a.VenceEn, zona); d <= 0 {
			return []string{nombre + ": último día"}
		} else if d <= 30 {
			if d == 1 {
				return []string{nombre + ": queda 1 día"}
			}
			return []string{fmt.Sprintf("%s: quedan %d días", nombre, d)}
		}
	}
	return nil
}

// diasHasta no cuenta hoy: cero es el último día. Un plan termina a medianoche.
func diasHasta(t time.Time, zona *time.Location) int {
	a, m, d := time.Now().In(zona).Date()
	return int(math.Round(t.Sub(time.Date(a, m, d, 0, 0, 0, 0, zona)).Hours()/24)) - 1
}

// venceTras es, en SQL, la medianoche en que termina un plan de $n días.
func venceTras(dias, zona string) string {
	return fmt.Sprintf(`((now() AT TIME ZONE %[2]s)::date + %[1]s::int + 1)::timestamp AT TIME ZONE %[2]s`, dias, zona)
}

// hayLugar comprueba que entre una persona más. La empresa ya debe estar bloqueada
// por la transacción, para que dos invitaciones a la vez no pasen el límite.
func hayLugar(ctx context.Context, tx pgx.Tx, tenant, correo string) error {
	var tope *int64
	var ocupados int64
	if err := tx.QueryRow(ctx, `SELECT coalesce(t.personas, pl.personas), (SELECT count(*) FROM (
		    SELECT u.correo FROM plataforma.membresia m JOIN plataforma.usuario u ON u.id = m.usuario_id WHERE m.tenant_id = t.id
		    UNION SELECT i.correo FROM plataforma.invitacion i WHERE i.tenant_id = t.id AND i.aceptada_en IS NULL AND i.vence_en > now()) x WHERE x.correo <> $2)
		FROM plataforma.tenant t JOIN plataforma.plan pl ON pl.id = t.plan WHERE t.id = $1`, tenant, correo).Scan(&tope, &ocupados); err != nil {
		return err
	}
	if tope != nil && ocupados >= *tope {
		return sdk.ErrLimite("personas, contando las invitaciones pendientes", *tope)
	}
	return nil
}

// verPlanes es público: lo usan el registro y la portada.
func (p *Plataforma) verPlanes(w http.ResponseWriter, r *http.Request) error {
	ps, err := p.planes(r.Context())
	if err != nil {
		return err
	}
	oferta, err := p.oferta(r.Context())
	if err != nil {
		return err
	}
	return anfitrion.JSON(w, 200, map[string]any{"registro": len(oferta) > 0, "sistemas": oferta, "planes": ps})
}

// oferta son los módulos que una empresa puede elegir por su cuenta.
func (p *Plataforma) oferta(ctx context.Context) ([]moduloAdmin, error) {
	var ids []string
	if err := p.bd.QueryRow(ctx, `SELECT ARRAY(SELECT modulo FROM plataforma.oferta)`).Scan(&ids); err != nil {
		return nil, err
	}
	ms := []moduloAdmin{}
	for _, m := range p.manifiestos {
		if slices.Contains(ids, m.ID) {
			ms = append(ms, moduloAdmin{m.ID, m.Nombre})
		}
	}
	return ms, nil
}

type entradaPlan struct {
	Nombre  string `json:"nombre"`
	Detalle string `json:"detalle"`
	Dias    *int   `json:"dias"`
	limites
}

const errLimites = "Usa números enteros desde 1, o déjalo vacío para no poner límite."

// cambiarPlan vale al instante para todas las empresas que lo tienen, salvo la
// duración, que vale para las nuevas.
func (p *Plataforma) cambiarPlan(w http.ResponseWriter, r *http.Request, s *sesion) error {
	var d entradaPlan
	if err := sdk.LeerJSON(w, r, &d); err != nil {
		return err
	}
	id, campos := r.PathValue("id"), map[string]string{}
	d.Nombre, d.Detalle = strings.TrimSpace(d.Nombre), strings.TrimSpace(d.Detalle)
	if n := utf8.RuneCountInString(d.Nombre); n < 1 || n > 40 {
		campos["nombre"] = "Escribe un nombre de hasta 40 letras."
	}
	if utf8.RuneCountInString(d.Detalle) > 120 {
		campos["detalle"] = "Usa hasta 120 letras."
	}
	if id == planDemo && (d.Dias == nil || *d.Dias < 1 || *d.Dias > 365) {
		campos["dias"] = "Escribe cuántos días dura, de 1 a 365."
	}
	if !d.valido() {
		campos["limites"] = errLimites
	}
	if len(campos) > 0 {
		return sdk.ErrDatos(campos)
	}
	if id != planDemo { // los demás no vencen solos
		d.Dias = nil
	}
	return pgxVacio(w, pgx.BeginFunc(r.Context(), p.bd, func(tx pgx.Tx) error {
		if err := unaFila(tx.Exec(r.Context(), `UPDATE plataforma.plan SET nombre = $2, detalle = $3, dias = $4,
			personas = $5, registros = $6, movimientos = $7, espacio_mb = $8 WHERE id = $1`,
			id, d.Nombre, d.Detalle, d.Dias, d.Personas, d.Registros, d.Movimientos, d.EspacioMB)); err != nil {
			return err
		}
		return auditar(r.Context(), tx, evento{usuario: &s.UsuarioID, accion: "plan.modificado", objeto: id})
	}))
}

// cambiarOferta elige qué módulos se ofrecen al registrarse. Ninguno lo cierra.
func (p *Plataforma) cambiarOferta(w http.ResponseWriter, r *http.Request, s *sesion) error {
	ctx := r.Context()
	var d struct {
		Modulos []string `json:"modulos"`
	}
	if err := sdk.LeerJSON(w, r, &d); err != nil {
		return err
	}
	if err := p.existen(d.Modulos); err != nil {
		return err
	}
	return pgxVacio(w, pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM plataforma.oferta WHERE modulo <> ALL ($1::text[])`, d.Modulos); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO plataforma.oferta SELECT DISTINCT unnest($1::text[]) ON CONFLICT DO NOTHING`, d.Modulos); err != nil {
			return err
		}
		return auditar(ctx, tx, evento{usuario: &s.UsuarioID, accion: "oferta.modificada"})
	}))
}

func (p *Plataforma) existen(modulos []string) error {
	for _, m := range modulos {
		if !slices.ContainsFunc(p.manifiestos, func(x sdk.Manifiesto) bool { return x.ID == m }) {
			return sdk.ErrDatos(map[string]string{"modulos": fmt.Sprintf("No existe el módulo %q.", m)})
		}
	}
	return nil
}
