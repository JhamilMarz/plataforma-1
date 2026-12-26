package plataforma

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

// La Demo es una empresa más, con una cuenta compartida que usa los módulos
// pero no administra: no puede invitar ni enviar correos.

var duracionDemo = duracion{30 * time.Minute, 2 * time.Hour}

func (p *Plataforma) hayDemo(ctx context.Context) (hay bool, err error) {
	err = p.bd.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM plataforma.tenant t JOIN plataforma.tenant_modulo m ON m.tenant_id = t.id WHERE t.demo AND t.activa)`).Scan(&hay)
	return hay, err
}

func (p *Plataforma) entrarDemo(w http.ResponseWriter, r *http.Request) error {
	hay, err := p.hayDemo(r.Context())
	if err != nil {
		return err
	}
	if !hay {
		return sdk.ErrNoEncontrado()
	}
	if codigo := p.cookie(r, "sesion"); codigo != "" {
		if err := p.cerrarSesion(r.Context(), huella(codigo)); err != nil {
			return err
		}
	}
	var usuario string
	if err := p.bd.QueryRow(r.Context(), `SELECT id::text FROM plataforma.usuario WHERE demo`).Scan(&usuario); err != nil {
		return err
	}
	if err := p.abrirSesion(r.Context(), w, sesionNueva{usuario: usuario, duracion: duracionDemo}); err != nil {
		return err
	}
	return anfitrion.JSON(w, 200, map[string]string{"url": "/t/demo"})
}

// reiniciarDemo borra lo que dejaron las visitas y vuelve a cargar los
// ejemplos de cada módulo activo.
func (p *Plataforma) reiniciarDemo(ctx context.Context) error {
	var e sdk.Empresa
	var u sdk.Usuario
	var activos []string
	if err := p.bd.QueryRow(ctx, `UPDATE plataforma.tenant t SET reiniciada_en = now() FROM plataforma.usuario u WHERE t.demo AND u.demo
		RETURNING t.id::text, t.slug, t.nombre, u.id::text, u.nombre, ARRAY(SELECT modulo FROM plataforma.tenant_modulo m WHERE m.tenant_id = t.id)`).
		Scan(&e.ID, &e.Slug, &e.Nombre, &u.ID, &u.Nombre, &activos); err != nil {
		return err
	}
	var errs []error
	for _, m := range p.manifiestos {
		if !slices.Contains(activos, m.ID) {
			continue
		}
		// Con el rol del módulo, RLS impide borrar datos de otra empresa.
		err := sdk.EnTx(ctx, p.bd, m.ID, e, u, func(tx sdk.Tx) error {
			for _, t := range slices.Backward(m.Tablas) {
				if _, err := tx.Ejecutar(fmt.Sprintf(`DELETE FROM %s.%s`, m.ID, t.Nombre)); err != nil {
					return err
				}
			}
			return p.instalados[m.ID].Ejemplos(tx)
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("reiniciar %s: %w", m.ID, err))
		}
	}
	return errors.Join(errs...)
}

// reiniciarDemoSiToca lo hace una vez al día, a las 4:00 de Bolivia. Si hay
// varias instancias, solo una lo hace.
func (p *Plataforma) reiniciarDemoSiToca(ctx context.Context) error {
	var id string
	err := p.bd.QueryRow(ctx, `UPDATE plataforma.tenant SET reiniciada_en = now()
		WHERE demo AND activa AND reiniciada_en < date_trunc('day', now() - interval '8 hours', 'UTC') + interval '8 hours' RETURNING id::text`).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return p.reiniciarDemo(ctx)
}
