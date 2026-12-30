package dominio

// Contacto es un cliente o un proveedor.
type Contacto struct {
	ID        string `json:"id"`
	Nombre    string `json:"nombre"`
	Documento string `json:"documento"`
	Telefono  string `json:"telefono"`
	Correo    string `json:"correo"`
	Direccion string `json:"direccion"`
	Nota      string `json:"nota"`
	// Saldo es lo que debe un cliente o lo que se debe a un proveedor.
	Saldo string `json:"saldo"`
}

// DatosContacto es lo que la persona ingresa. Solo el nombre es obligatorio.
type DatosContacto struct {
	Nombre    string `json:"nombre"`
	Documento string `json:"documento"`
	Telefono  string `json:"telefono"`
	Correo    string `json:"correo"`
	Direccion string `json:"direccion"`
	Nota      string `json:"nota"`
}

// Normalizar limpia los datos y devuelve los errores por campo.
func (d DatosContacto) Normalizar() (DatosContacto, map[string]string) {
	d.Nombre, d.Documento, d.Telefono = limpio(d.Nombre), limpio(d.Documento), limpio(d.Telefono)
	d.Correo, d.Direccion, d.Nota = limpio(d.Correo), limpio(d.Direccion), limpio(d.Nota)
	e := errores{}
	e.si(d.Nombre == "", "nombre", "Escribe el nombre.")
	e.largo(d.Nombre, "nombre", 200)
	e.largo(d.Documento, "documento", 40)
	e.largo(d.Telefono, "telefono", 40)
	e.largo(d.Correo, "correo", 200)
	e.si(d.Correo != "" && !reCorreo.MatchString(d.Correo), "correo", "Escribe un correo válido, como ana@ejemplo.com.")
	e.largo(d.Direccion, "direccion", 300)
	e.largo(d.Nota, "nota", 1000)
	return d, e
}
