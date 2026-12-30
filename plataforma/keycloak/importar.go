package keycloak

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

// Importar crea la cuenta con la contraseña que la persona ya usa en otro
// proveedor. Recibe su huella Argon2, nunca la contraseña. Keycloak la cambia
// a sus propios parámetros la primera vez que la persona entra.
func (c *Cuentas) Importar(ctx context.Context, correo, nombre, argon2 string) (string, error) {
	credencial, err := credencialArgon2(argon2)
	if err != nil {
		return "", err
	}
	return c.api.pedir(ctx, "POST", "/users", objeto{"username": correo, "email": correo,
		"emailVerified": true, "enabled": true, "firstName": nombre, "credentials": []objeto{credencial}}, nil)
}

// credencialArgon2 traduce $argon2id$v=19$m=32768,t=3,p=2$sal$huella.
func credencialArgon2(texto string) (objeto, error) {
	p := strings.Split(texto, "$")
	if len(p) != 6 || p[1] != "argon2id" || p[2] != "v=19" {
		return nil, errors.New("la contraseña no está guardada con Argon2id")
	}
	param := map[string]string{}
	for _, x := range strings.Split(p[3], ",") {
		k, v, _ := strings.Cut(x, "=")
		param[k] = v
	}
	vueltas, err := strconv.Atoi(param["t"])
	if err != nil {
		return nil, errors.New("faltan los parámetros de Argon2id")
	}
	relleno := func(s string) string { return s + strings.Repeat("=", (4-len(s)%4)%4) }
	datos, err := json.Marshal(objeto{"algorithm": "argon2", "hashIterations": vueltas, "additionalParameters": map[string][]string{
		"type": {"id"}, "version": {"1.3"}, "memory": {param["m"]}, "parallelism": {param["p"]}, "hashLength": {strconv.Itoa(len(p[5]) * 3 / 4)}}})
	if err != nil {
		return nil, err
	}
	secreto, err := json.Marshal(objeto{"value": relleno(p[5]), "salt": relleno(p[4]), "additionalParameters": objeto{}})
	return objeto{"type": "password", "credentialData": string(datos), "secretData": string(secreto)}, err
}
