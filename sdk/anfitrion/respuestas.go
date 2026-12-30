package anfitrion

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"

	"plataforma/sdk"
)

// Fallos convierte errores en respuestas y registra los inesperados.
type Fallos struct {
	Log *slog.Logger
	// Detallado agrega el texto de los errores al registro. Solo para
	// desarrollo, porque puede contener datos.
	Detallado bool
}

// JSON responde v.
func JSON(w http.ResponseWriter, estado int, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	responder(w, estado, b)
	return nil
}

func responder(w http.ResponseWriter, estado int, cuerpo []byte) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if cuerpo != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
	}
	w.WriteHeader(estado)
	w.Write(cuerpo)
}

// Responder responde siempre con el mismo formato: {"error": {codigo, mensaje, campos}}.
func (s Fallos) Responder(w http.ResponseWriter, r *http.Request, err error) {
	var e *sdk.Error
	if !errors.As(err, &e) {
		s.Registrar(r, err)
		e = &sdk.Error{Estado: 500, Codigo: "error_interno", Mensaje: "Algo falló de nuestro lado. Intenta de nuevo."}
	}
	b, _ := json.Marshal(map[string]*sdk.Error{"error": e})
	responder(w, e.Estado, b)
}

// Registrar anota el fallo sin datos personales: los mensajes de PostgreSQL
// pueden incluir valores de las filas.
func (s Fallos) Registrar(r *http.Request, err error) {
	attrs := []any{"metodo", r.Method, "patron", r.Pattern, "tipo", fmt.Sprintf("%T", err)}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		attrs = append(attrs, "sqlstate", pg.Code, "tabla", pg.TableName, "restriccion", pg.ConstraintName)
	}
	var nube *ErrNube
	if errors.As(err, &nube) { // no lleva datos de personas ni claves
		attrs = append(attrs, "almacen", nube.Error())
	}
	if s.Detallado {
		attrs = append(attrs, "error", err.Error())
	}
	s.Log.Error("petición fallida", attrs...)
}
