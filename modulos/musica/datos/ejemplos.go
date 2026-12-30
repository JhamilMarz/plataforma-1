package datos

import (
	"fmt"
	"io"

	"plataforma/modulos/musica/dominio"
	"plataforma/modulos/musica/muestras"
	"plataforma/sdk"
)

// Ejemplos agrega las tres pistas de muestra, con una lista y un me gusta.
func Ejemplos(tx sdk.Tx) error {
	var ids []string
	for n := int16(1); n <= muestras.Total; n++ {
		f, err := muestras.Audio(n)
		if err != nil {
			return err
		}
		a, err := dominio.LeerMP3(f)
		if err != nil {
			return err
		}
		tamano, err := f.Seek(0, io.SeekEnd)
		if err != nil {
			return err
		}
		id, err := sdk.Valor[string](tx, `SELECT uuidv7()::text`)
		if err != nil {
			return err
		}
		if err := Insertar(tx, Nueva{ID: id, Huella: fmt.Sprintf("muestra-%d", n), Tamano: tamano, Audio: a, Ejemplo: &n}); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	l, err := CrearLista(tx, dominio.DatosLista{Nombre: "Para empezar", Descripcion: "Pistas cortas para probar el reproductor."})
	if err != nil {
		return err
	}
	if err := Agregar(tx, l.ID, ids); err != nil {
		return err
	}
	if err := Escuchada(tx, ids[0]); err != nil {
		return err
	}
	return Marcar(tx, ids[1], true)
}
