package sdk

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// Error es un fallo que se muestra a la persona. Cualquier otro error se
// registra y responde 500 sin detalles.
type Error struct {
	Estado  int               `json:"-"`
	Codigo  string            `json:"codigo"`
	Mensaje string            `json:"mensaje"`
	Campos  map[string]string `json:"campos,omitempty"`
}

func (e *Error) Error() string { return e.Codigo + ": " + e.Mensaje }

// ErrDatos indica campos inválidos: campo -> mensaje para la persona.
func ErrDatos(campos map[string]string) error {
	return &Error{Estado: 422, Codigo: "datos_invalidos", Mensaje: "Revisa los datos ingresados.", Campos: campos}
}

// ErrSolicitud indica que la petición está mal formada.
func ErrSolicitud(mensaje string) error {
	return &Error{Estado: 400, Codigo: "solicitud_invalida", Mensaje: mensaje}
}

// ErrNoEncontrado indica que el recurso no existe o es de otra empresa.
func ErrNoEncontrado() error {
	return &Error{Estado: 404, Codigo: "no_encontrado", Mensaje: "No se encontró lo que buscas."}
}

// ErrConflicto indica que una regla de negocio impide la operación.
func ErrConflicto(mensaje string) error {
	return &Error{Estado: 409, Codigo: "conflicto", Mensaje: mensaje}
}

// EsDuplicado dice si err viene de la restricción única indicada.
func EsDuplicado(err error, restriccion string) bool {
	return esPg(err, "23505", restriccion)
}

// EsReferencia dice si err viene de la clave foránea indicada.
func EsReferencia(err error, restriccion string) bool {
	return esPg(err, "23503", restriccion) || esPg(err, "23001", restriccion)
}

func esPg(err error, codigo, restriccion string) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == codigo && pg.ConstraintName == restriccion
}
