package main

import (
	"os/exec"
	"strings"
	"testing"
)

// El simulador de identidad no puede llegar a producción.
func TestSinSimulador(t *testing.T) {
	b, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range strings.Fields(string(b)) {
		if p == "plataforma/sdk/devkit" || p == "plataforma/sdk/conformidad" || p == "testing" {
			t.Errorf("la plataforma incluye %s", p)
		}
	}
}
