// Package rauthy habla con la API de Rauthy, el proveedor de cuentas liviano:
// ajusta sus reglas al desplegar y crea cuentas cuando se acepta una
// invitación. El resto de su configuración está en infra/rauthy.
package rauthy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type objeto = map[string]any

type api struct {
	http  *http.Client
	base  string // .../auth/v1
	clave string // nombre$secreto
}

// pedir llama a la API y devuelve el estado. Solo es un error lo que no sea
// 2xx ni esté en espera.
func (a api) pedir(ctx context.Context, metodo, camino string, cuerpo, dest any, espera ...int) (int, error) {
	b, err := json.Marshal(cuerpo)
	if err != nil {
		return 0, err
	}
	r, err := http.NewRequestWithContext(ctx, metodo, a.base+camino, bytes.NewReader(b))
	if err != nil {
		return 0, err
	}
	r.Header.Set("Authorization", "API-Key "+a.clave)
	r.Header.Set("Content-Type", "application/json")
	resp, err := a.http.Do(r)
	if err != nil {
		return 0, fmt.Errorf("rauthy: %s no respondió", metodo) // la dirección puede llevar un correo
	}
	defer resp.Body.Close()
	for _, e := range espera {
		if resp.StatusCode == e {
			return e, nil
		}
	}
	if resp.StatusCode/100 != 2 {
		var e struct{ Error string }
		json.NewDecoder(io.LimitReader(resp.Body, 2000)).Decode(&e)
		return resp.StatusCode, fmt.Errorf("rauthy: %s respondió %d %s", metodo, resp.StatusCode, e.Error)
	}
	if dest != nil {
		return resp.StatusCode, json.NewDecoder(resp.Body).Decode(dest)
	}
	return resp.StatusCode, nil
}

func nueva(urlRauthy, clave string) api {
	return api{&http.Client{Timeout: 10 * time.Second}, urlRauthy + "/auth/v1", clave}
}

// Cuentas administra las cuentas de las personas.
type Cuentas struct{ api api }

func NuevasCuentas(urlRauthy, clave string) *Cuentas {
	return &Cuentas{nueva(urlRauthy, "cuentas$"+clave)}
}

// Invitar crea la cuenta y devuelve su id. Rauthy envía el enlace para crear la
// contraseña o la passkey, que así nunca pasan por la plataforma.
//
// Si ya había una cuenta con ese correo, la reemplaza: es de un intento que no
// terminó, o de un super admin que perdió su passkey. La cuenta solo guarda la
// forma de entrar, y Rauthy solo deja elegir passkey en una nueva.
func (c *Cuentas) Invitar(ctx context.Context, correo, _ string, _ bool) (string, error) {
	var u struct{ ID string }
	estado, err := c.api.pedir(ctx, "GET", "/users/email/"+url.PathEscape(correo), nil, &u, http.StatusNotFound)
	if err != nil {
		return "", err
	}
	if estado != http.StatusNotFound {
		if _, err := c.api.pedir(ctx, "DELETE", "/users/"+u.ID, nil, nil); err != nil {
			return "", err
		}
	}
	_, err = c.api.pedir(ctx, "POST", "/users", objeto{"email": correo, "language": "es", "roles": []string{}}, &u)
	return u.ID, err
}

// Preparar ajusta lo que Rauthy guarda en su base y no en su configuración.
// Se ejecuta en cada despliegue y repetirlo no cambia nada.
func Preparar(ctx context.Context, urlRauthy, clave string) error {
	a := nueva(urlRauthy, "preparar$"+clave)
	if err := a.esperar(ctx); err != nil {
		return err
	}
	// Un mínimo largo, sin exigir símbolos ni vencimiento, como recomienda NIST.
	if _, err := a.pedir(ctx, "PUT", "/password_policy", objeto{"length_min": 10, "length_max": 128}, nil); err != nil {
		return fmt.Errorf("reglas de contraseña: %w", err)
	}
	for _, cliente := range []string{"rauthy", "plataforma-web"} {
		if _, err := a.pedir(ctx, "PUT", "/theme/"+cliente, tema(cliente), nil); err != nil {
			return fmt.Errorf("colores: %w", err)
		}
	}
	return nil
}

// esperar da un minuto a que Rauthy arranque.
func (a api) esperar(ctx context.Context) error {
	for limite := time.Now().Add(time.Minute); ; {
		_, err := a.pedir(ctx, "GET", "/health", nil, nil)
		if err == nil || time.Now().After(limite) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

// tema copia los colores de web/estilos/tokens.css, en tono, saturación y luz.
func tema(cliente string) objeto {
	colores := func(texto, fuerte, fondo, fondoAlto, accion, error [3]int, boton string) objeto {
		return objeto{"text": texto, "text_high": fuerte, "bg": fondo, "bg_high": fondoAlto, "action": accion, "accent": accion,
			"error": error, "btn_text": boton, "theme_sun": "hsla(var(--action) / .7)", "theme_moon": "hsla(var(--accent) / .85)"}
	}
	return objeto{"client_id": cliente, "border_radius": "6px",
		"light": colores([3]int{150, 10, 25}, [3]int{150, 10, 12}, [3]int{90, 11, 96}, [3]int{120, 6, 89}, [3]int{165, 57, 27}, [3]int{4, 65, 42}, "white"),
		"dark":  colores([3]int{135, 8, 80}, [3]int{135, 10, 92}, [3]int{150, 9, 9}, [3]int{156, 8, 17}, [3]int{162, 44, 61}, [3]int{4, 80, 70}, "hsl(var(--bg))")}
}
