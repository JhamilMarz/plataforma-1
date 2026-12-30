package devkit

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"

	"plataforma/sdk"
	"plataforma/sdk/anfitrion"
)

const cookiePersona = "devkit_persona"

// Empresas simuladas.
var empresas = []sdk.Empresa{
	{ID: "00000000-0000-7000-8000-00000000000a", Slug: "andina", Nombre: "Comercial Andina", Moneda: "BOB", Zona: "America/La_Paz"},
	{ID: "00000000-0000-7000-8000-00000000000b", Slug: "del-sur", Nombre: "Distribuidora del Sur", Moneda: "PEN", Zona: "America/Lima"},
}

type persona struct {
	sdk.Usuario
	Rol      string `json:"rol"`
	permisos map[string]bool
}

// identidad simula las sesiones: hay una persona por cada rol sugerido en el
// manifiesto, más una sin permisos. Todas pertenecen a las dos empresas.
type identidad struct {
	modulo   string
	personas []persona
}

func nuevaIdentidad(man sdk.Manifiesto) identidad {
	id := identidad{modulo: man.ID}
	agregar := func(rol string, permisos []string) {
		p := persona{Rol: rol, permisos: map[string]bool{}}
		p.ID = fmt.Sprintf("00000000-0000-7000-9000-%012d", len(id.personas)+1)
		p.Nombre = "Persona " + rol
		for _, x := range permisos {
			p.permisos[x] = true
		}
		id.personas = append(id.personas, p)
	}
	// Primero el rol con más permisos, que es el más cómodo para empezar.
	roles := slices.Sorted(maps.Keys(man.RolesSugeridos))
	slices.SortStableFunc(roles, func(a, b string) int {
		return len(man.RolesSugeridos[b]) - len(man.RolesSugeridos[a])
	})
	for _, r := range roles {
		agregar(r, man.RolesSugeridos[r])
	}
	agregar("Sin permisos", nil)
	return id
}

func (i identidad) actual(r *http.Request) persona {
	if c, err := r.Cookie(cookiePersona); err == nil {
		for _, p := range i.personas {
			if p.ID == c.Value {
				return p
			}
		}
	}
	return i.personas[0]
}

func (i identidad) Resolver(r *http.Request, slug string) (anfitrion.Acceso, error) {
	for _, e := range empresas {
		if e.Slug == slug {
			p := i.actual(r)
			return anfitrion.Acceso{Empresa: e, Usuario: p.Usuario, Permisos: p.permisos,
				Modulos: map[string]bool{i.modulo: true}}, nil
		}
	}
	return anfitrion.Acceso{}, anfitrion.ErrSinAcceso
}

// Equipo devuelve las personas simuladas que tienen el permiso.
func (i identidad) Equipo(_ context.Context, _ sdk.Empresa, permiso string) (us []sdk.Usuario, _ error) {
	for _, p := range i.personas {
		if p.permisos[permiso] {
			us = append(us, p.Usuario)
		}
	}
	slices.SortFunc(us, func(a, b sdk.Usuario) int { return strings.Compare(a.Nombre, b.Nombre) })
	return us, nil
}
