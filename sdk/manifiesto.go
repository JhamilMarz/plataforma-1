package sdk

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Manifiesto es el contenido de modulo.yaml.
type Manifiesto struct {
	ID             string              `yaml:"id"`
	Nombre         string              `yaml:"nombre"`
	Version        string              `yaml:"version"`
	SDK            int                 `yaml:"sdk"`
	Permisos       map[string]string   `yaml:"permisos"`
	RolesSugeridos map[string][]string `yaml:"roles_sugeridos"`
	Menu           []EntradaMenu       `yaml:"menu"`
	Tablas         []Tabla             `yaml:"tablas"`
}

// EntradaMenu es un enlace del módulo, visible solo con su permiso.
type EntradaMenu struct {
	Texto   string `yaml:"texto" json:"texto"`
	Ruta    string `yaml:"ruta" json:"ruta"`
	Permiso string `yaml:"permiso" json:"-"`
}

// Tabla declara una tabla del módulo. El orden importa: una tabla va después
// de las que referencia.
type Tabla struct {
	Nombre string `yaml:"nombre"`
	// DatosSensibles es obligatorio, para que siempre sea una decisión.
	DatosSensibles *bool `yaml:"datos_sensibles"`
}

var (
	reID      = regexp.MustCompile(`^[a-z][a-z0-9_]{1,30}$`)
	reAccion  = regexp.MustCompile(`^[a-z][a-z0-9_.]*$`)
	reVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	// Nombres ya usados por la plataforma o por PostgreSQL.
	reservados = []string{"sdk", "plataforma", "public", "information_schema", "keycloak"}
)

// LeerManifiesto lee y valida modulo.yaml, e informa todos los fallos juntos.
func LeerManifiesto(f fs.FS) (Manifiesto, error) {
	var m Manifiesto
	b, err := fs.ReadFile(f, "modulo.yaml")
	if err != nil {
		return m, err
	}
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if err := d.Decode(&m); err != nil {
		return m, fmt.Errorf("modulo.yaml: %w", err)
	}
	return m, m.validar()
}

func (m Manifiesto) validar() error {
	var errs []error
	falla := func(f string, a ...any) { errs = append(errs, fmt.Errorf("modulo.yaml: "+f, a...)) }

	if !reID.MatchString(m.ID) || slices.Contains(reservados, m.ID) || strings.HasPrefix(m.ID, "pg_") {
		falla("id %q no es válido o está reservado: usa minúsculas, números y _", m.ID)
	}
	if m.Nombre == "" {
		falla("falta nombre")
	}
	if !reVersion.MatchString(m.Version) {
		falla("version %q debe tener la forma 1.2.3", m.Version)
	}
	if m.SDK != Version {
		falla("sdk es %d, pero esta plataforma usa %d", m.SDK, Version)
	}
	if len(m.Permisos) == 0 {
		falla("declara al menos un permiso")
	}
	for p := range m.Permisos {
		if !strings.HasPrefix(p, m.ID+".") || !reAccion.MatchString(p) {
			falla("el permiso %q debe empezar con %q", p, m.ID+".")
		}
	}
	for rol, ps := range m.RolesSugeridos {
		for _, p := range ps {
			if _, ok := m.Permisos[p]; !ok {
				falla("el rol %q usa el permiso no declarado %q", rol, p)
			}
		}
	}
	for _, e := range m.Menu {
		if _, ok := m.Permisos[e.Permiso]; !ok {
			falla("el menú %q usa el permiso no declarado %q", e.Texto, e.Permiso)
		}
		if e.Texto == "" || !strings.HasPrefix(e.Ruta, "/") {
			falla("cada entrada de menú necesita texto y una ruta que empiece con /")
		}
	}
	vistas := map[string]bool{}
	for _, t := range m.Tablas {
		if !reID.MatchString(t.Nombre) || vistas[t.Nombre] {
			falla("la tabla %q no es válida o está repetida", t.Nombre)
		}
		vistas[t.Nombre] = true
		if t.DatosSensibles == nil {
			falla("la tabla %q debe indicar datos_sensibles: true o false", t.Nombre)
		}
	}
	return errors.Join(errs...)
}
