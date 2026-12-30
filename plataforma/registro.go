package plataforma

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"golang.org/x/text/unicode/norm"

	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

// Una empresa se registra sola y empieza en la demo. La persona y la empresa se
// crean recién cuando ella entra por primera vez, con su contraseña o con
// Google: eso demuestra que el correo es suyo. Por eso toda cuenta de la
// plataforma tiene su correo comprobado.

const (
	duraRegistro = 7 * 24 * time.Hour
	// Cuántas empresas en demo puede tener una persona, vencidas o no.
	maximoDemos = 2
)

var errDemos = sdk.ErrConflicto(fmt.Sprintf("Ya registraste %d empresas en demo. Pide un plan para una de ellas y podrás registrar otra.", maximoDemos))

var errRegistros error = &sdk.Error{Estado: 429, Codigo: "demasiados_registros", Mensaje: "Hubo muchos registros seguidos. Espera una hora y vuelve a probar."}

// altaEmpresa son los datos de la empresa que alguien registra.
type altaEmpresa struct {
	Empresa string   `json:"empresa"`
	Modulos []string `json:"modulos"`
	region
}

type entradaRegistro struct {
	altaEmpresa
	// Solo si la persona aún no entró.
	Correo string `json:"correo"`
	Nombre string `json:"nombre"`
	Metodo string `json:"metodo"` // "google" o "clave"
}

// registrar responde qué sigue: "listo" si ya entró, "entrar" para ir a Google o
// "correo". Este último es igual si el correo ya tiene cuenta, para no revelarlo.
func (p *Plataforma) registrar(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var d entradaRegistro
	if err := sdk.LeerJSON(w, r, &d); err != nil {
		return err
	}
	campos := map[string]string{}
	var ok bool
	if d.Empresa, ok = nombreEmpresa(d.Empresa); !ok {
		campos["empresa"] = errNombreEmpresa
	}
	d.revisar(campos)
	oferta, err := p.oferta(ctx)
	if err != nil {
		return err
	}
	if len(oferta) == 0 {
		return &sdk.Error{Estado: 403, Codigo: "registro_cerrado", Mensaje: "Por ahora no se pueden registrar empresas nuevas."}
	}
	elegidos := 0
	for _, m := range oferta {
		for _, x := range d.Modulos {
			if x == m.ID {
				elegidos++
			}
		}
	}
	if elegidos == 0 || elegidos != len(d.Modulos) {
		campos["modulos"] = "Elige al menos un sistema de la lista."
	}

	s, err := p.sesionDe(r)
	if err != nil && !errors.Is(err, anfitrion.ErrSinSesion) {
		return err
	}
	conGoogle := s == nil && d.Metodo == "google" && p.cfg.GoogleID != ""
	if s == nil && !conGoogle {
		if d.Correo, ok = normalizarCorreo(d.Correo); !ok {
			campos["correo"] = "Escribe un correo válido."
		}
		if d.Nombre, ok = nombrePersona(d.Nombre); !ok {
			campos["nombre"] = errNombrePersona
		}
	}
	if len(campos) > 0 {
		return sdk.ErrDatos(campos)
	}
	if !p.registrosIP.permitir(p.ip(r)) {
		return errRegistros
	}

	if s != nil {
		var slug string
		if err := pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) (err error) {
			slug, err = p.crearDemo(ctx, tx, s.UsuarioID, d.altaEmpresa)
			return err
		}); err != nil {
			return err
		}
		return anfitrion.JSON(w, 200, map[string]string{"paso": "listo", "url": "/t/" + slug})
	}
	if conGoogle {
		i := nuevoIntento("/", true)
		i.Alta = &d.altaEmpresa
		u, err := p.empezarIngreso(ctx, w, i, false)
		if err != nil {
			return err
		}
		return anfitrion.JSON(w, 200, map[string]string{"paso": "entrar", "url": u})
	}
	if !p.registrosTotal.permitir("") {
		return errRegistros
	}
	if !p.registrosCorreo.permitir(d.Correo) {
		return &sdk.Error{Estado: 429, Codigo: "demasiados_registros", Mensaje: "Ya enviamos varios mensajes a ese correo. Revisa también la carpeta de spam, o espera una hora."}
	}
	// Los dos caminos tardan distinto: sin esperar, el tiempo diría si el correo
	// ya tiene cuenta.
	pausa := time.After(p.pausaRegistro)
	err = p.registrarCorreo(ctx, d)
	<-pausa
	if err != nil {
		p.log.Error("registrar", "tipo", fmt.Sprintf("%T", err))
		return &sdk.Error{Estado: 502, Codigo: "correo_no_enviado", Mensaje: "No se pudo enviar el correo. Intenta de nuevo en unos minutos."}
	}
	return anfitrion.JSON(w, 200, map[string]string{"paso": "correo"})
}

func (p *Plataforma) registrarCorreo(ctx context.Context, d entradaRegistro) error {
	return pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) error {
		if err := reservarCorreo(ctx, tx, d.Correo); err != nil {
			return err
		}
		var existe bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM plataforma.usuario WHERE correo = $1)`, d.Correo).Scan(&existe); err != nil {
			return err
		}
		if existe {
			return p.cfg.Correo.Enviar(ctx, d.Correo, "Ya tienes una cuenta", "Quisiste registrar una empresa con este correo, que ya tiene una cuenta.\n\n"+
				"Entra con ella y registra la empresa desde ahí:\n\n"+p.cfg.URLPublica+"/entrar?volver=/registro\n\nSi no fuiste tú, ignora este mensaje.\n")
		}
		// El proveedor envía el enlace para crear la contraseña. Aún no hay
		// persona ni empresa: las crea completarRegistro.
		cuenta, err := p.cuentas.Invitar(ctx, d.Correo, d.Nombre, false)
		if err != nil {
			return err
		}
		empresa, err := json.Marshal(d.altaEmpresa)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO plataforma.registro (emisor, sujeto, correo, nombre, empresa, vence_en) VALUES ($1, $2, $3, $4, $5, now() + $6::interval)
			ON CONFLICT (emisor, sujeto) DO UPDATE SET nombre = excluded.nombre, empresa = excluded.empresa, vence_en = excluded.vence_en`,
			p.ingreso.emisor, cuenta, d.Correo, d.Nombre, empresa, duraRegistro)
		return err
	})
}

// reservarCorreo impide que dos peticiones creen a la vez la cuenta de un mismo
// correo: la segunda reemplazaría en el proveedor la que guardó la primera.
func reservarCorreo(ctx context.Context, tx pgx.Tx, correo string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(727003, hashtext($1))`, correo)
	return err
}

// completarRegistro crea la persona y su empresa en su primer ingreso. Devuelve
// "" si esa cuenta no tiene un registro pendiente.
func (p *Plataforma) completarRegistro(ctx context.Context, emisor, sujeto string) (usuario, slug string, err error) {
	err = pgx.BeginFunc(ctx, p.bd, func(tx pgx.Tx) error {
		var correo, nombre string
		var b []byte
		err := tx.QueryRow(ctx, `DELETE FROM plataforma.registro WHERE emisor = $1 AND sujeto = $2 AND vence_en > now() RETURNING correo, nombre, empresa`, emisor, sujeto).
			Scan(&correo, &nombre, &b)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		var alta altaEmpresa
		if err := json.Unmarshal(b, &alta); err != nil {
			return err
		}
		usuario, slug, err = p.registrarPersona(ctx, tx, emisor, sujeto, correo, nombre, alta)
		return err
	})
	return usuario, slug, err
}

// registrarPersona crea la empresa a nombre de quien demostró que el correo es
// suyo. Si ya tenía cuenta, usa esa.
func (p *Plataforma) registrarPersona(ctx context.Context, tx pgx.Tx, emisor, sujeto, correo, nombre string, alta altaEmpresa) (usuario, slug string, err error) {
	if err := reservarCorreo(ctx, tx, correo); err != nil {
		return "", "", err
	}
	var activo bool
	err = tx.QueryRow(ctx, `SELECT id::text, activo FROM plataforma.usuario WHERE correo = $1`, correo).Scan(&usuario, &activo)
	if errors.Is(err, pgx.ErrNoRows) {
		activo = true
		err = tx.QueryRow(ctx, `INSERT INTO plataforma.usuario (correo, nombre) VALUES ($1, $2) RETURNING id::text`, correo, nombre).Scan(&usuario)
	}
	if err != nil {
		return "", "", err
	}
	if !activo {
		return "", "", nil
	}
	if _, err := tx.Exec(ctx, `INSERT INTO plataforma.identidad (emisor, sujeto, usuario_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, emisor, sujeto, usuario); err != nil {
		return "", "", err
	}
	slug, err = p.crearDemo(ctx, tx, usuario, alta)
	return usuario, slug, err
}

// crearDemo crea la empresa con quien la registra como administrador.
func (p *Plataforma) crearDemo(ctx context.Context, tx pgx.Tx, usuario string, alta altaEmpresa) (slug string, err error) {
	// Bloquea a la persona, para que no pase el máximo con varias a la vez.
	if _, err := tx.Exec(ctx, `SELECT 1 FROM plataforma.usuario WHERE id = $1 FOR UPDATE`, usuario); err != nil {
		return "", err
	}
	var demos int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM plataforma.tenant WHERE creada_por = $1 AND plan = $2`, usuario, planDemo).Scan(&demos); err != nil {
		return "", err
	}
	if demos >= maximoDemos {
		return "", errDemos
	}
	var id string
	for base, i := slugDe(alta.Empresa), 0; id == ""; i++ {
		if slug = base; i > 0 {
			slug = fmt.Sprintf("%s-%d", base, 100+rand.IntN(900*i*i)) // cada vez, más opciones
		}
		err := tx.QueryRow(ctx, `INSERT INTO plataforma.tenant AS t (slug, nombre, plan, moneda, zona, creada_por, vence_en)
			SELECT $1, $2, pl.id, $3, $4, $5, `+venceTras("pl.dias", "$4::text")+` FROM plataforma.plan pl WHERE pl.id = $6
			ON CONFLICT (slug) DO NOTHING RETURNING id::text`, slug, alta.Empresa, alta.Moneda, alta.Zona, usuario, planDemo).Scan(&id)
		if err != nil && (!errors.Is(err, pgx.ErrNoRows) || i >= 20) {
			return "", err
		}
	}
	rol, err := p.equipar(ctx, tx, &usuario, id, alta.Modulos)
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO plataforma.membresia (tenant_id, usuario_id) VALUES ($1, $2)`, id, usuario); err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `INSERT INTO plataforma.membresia_rol (tenant_id, usuario_id, rol_id) VALUES ($1, $2, $3)`, id, usuario, rol)
	return slug, err
}

// slugDe convierte "Clínica Ñandú S.R.L." en "clinica-nandu-s-r-l".
func slugDe(nombre string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(nombre)) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
		case r < utf8.RuneSelf && b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
		if b.Len() >= 30 {
			break
		}
	}
	if s := strings.Trim(b.String(), "-"); len(s) >= 2 {
		return s
	}
	return "empresa"
}

const errNombrePersona = "Escribe tu nombre, de hasta 120 letras."

func nombrePersona(v string) (string, bool) {
	v = strings.TrimSpace(v)
	n := utf8.RuneCountInString(v)
	return v, n > 0 && n <= 120
}
