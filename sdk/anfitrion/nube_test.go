package anfitrion

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// El ejemplo «Get Bucket (List Objects)» de la documentación de AWS.
func TestFirmaDelEjemploDeAWS(t *testing.T) {
	r, _ := http.NewRequest("GET", "https://examplebucket.s3.amazonaws.com/?max-keys=2&prefix=J", nil)
	o := OpcionesNube{Region: "us-east-1", ID: "AKIAIOSFODNN7EXAMPLE", Clave: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"}
	o.firmar(r, huellaVacia, time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC))
	const firma = "34b48302e7b5fa45bde8084f4b7868a86f0a534bc59db6670ed5711ef69dc6f7"
	if v := r.Header.Get("Authorization"); !strings.HasSuffix(v, "Signature="+firma) {
		t.Errorf("otra firma: %s", v)
	}
}
