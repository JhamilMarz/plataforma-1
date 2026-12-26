package plataforma

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// limite cuenta peticiones por persona en ventanas de tiempo fijas. Vive en
// memoria: con varias instancias, cada una lleva su cuenta.
type limite struct {
	maximo  int
	ventana time.Duration
	mu      sync.Mutex
	hasta   time.Time
	cuenta  map[string]int
}

func nuevoLimite(maximo int, ventana time.Duration) *limite {
	return &limite{maximo: maximo, ventana: ventana}
}

func (l *limite) permitir(quien string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if ahora := time.Now(); ahora.After(l.hasta) {
		l.hasta, l.cuenta = ahora.Add(l.ventana), map[string]int{}
	}
	l.cuenta[quien]++
	return l.cuenta[quien] <= l.maximo
}

// ip es la dirección de quien pide. Detrás del proxy, que llega por la red
// interna, vale la última de X-Forwarded-For, porque la agrega el proxy. Las
// anteriores las puede inventar cualquiera.
func (p *Plataforma) ip(r *http.Request) string {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	dir, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	if dir = dir.Unmap(); dir.IsPrivate() || dir.IsLoopback() {
		xs := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if x, err := netip.ParseAddr(strings.TrimSpace(xs[len(xs)-1])); err == nil {
			dir = x.Unmap()
		}
	}
	if dir.Is6() { // una misma conexión suele tener una red /64 completa
		if red, err := dir.Prefix(64); err == nil {
			return red.String()
		}
	}
	return dir.String()
}
