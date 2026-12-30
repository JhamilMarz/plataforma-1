package devkit

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"plataforma/sdk"
)

func TestSoloFuncionaEnDesarrollo(t *testing.T) {
	buena := map[string]string{"ENTORNO": "desarrollo", "BD_MIGRADOR_URL": "x", "BD_APP_URL": "x",
		"DEVKIT_WEB": "x", "DEVKIT_DIRECCION": "127.0.0.1:8080", "DEVKIT_EN_DOCKER": "", "ARCHIVOS_CARPETA": "x"}
	for _, c := range []struct{ variable, valor, espera string }{
		{"ENTORNO", "desarrollo", ""},
		{"ENTORNO", "produccion", "ENTORNO=produccion"},
		{"ENTORNO", "", "falta la variable ENTORNO"},
		{"BD_APP_URL", "", "falta la variable BD_APP_URL"},
		{"DEVKIT_DIRECCION", "0.0.0.0:8080", "127.0.0.1"},
		{"DEVKIT_DIRECCION", ":8080", "127.0.0.1"},
	} {
		for k, v := range buena {
			t.Setenv(k, v)
		}
		t.Setenv(c.variable, c.valor)
		_, err := leerConfig()
		if (err == nil) != (c.espera == "") || (err != nil && !strings.Contains(err.Error(), c.espera)) {
			t.Errorf("%s=%q: se esperaba %q, se obtuvo %v", c.variable, c.valor, c.espera, err)
		}
	}
}

func TestManejador(t *testing.T) {
	web := t.TempDir()
	os.WriteFile(filepath.Join(web, "index.html"), []byte("inicio"), 0o600)
	os.WriteFile(filepath.Join(filepath.Dir(web), "secreto"), []byte("secreto"), 0o600)
	id := nuevaIdentidad(sdk.Manifiesto{ID: "x", RolesSugeridos: map[string][]string{"Poco": {"x.a"}, "Todo": {"x.a", "x.b"}}})
	if id.personas[0].Rol != "Todo" || len(id.personas) != 3 {
		t.Errorf("personas inesperadas: %+v", id.personas)
	}
	h := manejador(http.NotFoundHandler(), id, web)
	pedir := func(metodo, ruta, sitio string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(metodo, ruta, nil)
		r.Header.Set("Sec-Fetch-Site", sitio)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := pedir("GET", "/t/andina/m/x/algo", "none"); w.Code != 200 || w.Body.String() != "inicio" || w.Header().Get("Content-Security-Policy") == "" {
		t.Errorf("pantalla: %d %q", w.Code, w.Body)
	}
	if w := pedir("GET", "/%2e%2e/secreto", "none"); strings.Contains(w.Body.String(), "secreto") {
		t.Error("entregó un archivo fuera de la carpeta web")
	}
	if w := pedir("POST", "/devkit/persona/1", "same-origin"); w.Code != 204 {
		t.Errorf("cambiar persona: %d", w.Code)
	}
	if w := pedir("POST", "/devkit/persona/1", "cross-site"); w.Code != 403 {
		t.Errorf("aceptó un cambio pedido por otro sitio: %d", w.Code)
	}
}
