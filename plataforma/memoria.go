package plataforma

import (
	"maps"
	"sync"
	"time"

	"plataforma/sdk/anfitrion"
)

// duraMemoria es cuánto se reutiliza una sesión sin volver a leerla.
const duraMemoria = 5 * time.Minute

// memoria guarda por unos minutos quién es cada sesión y qué puede hacer en
// sus empresas, para no leerlo de la base en cada petición. Todo cambio hecho
// desde la plataforma la vacía (ver rutas), así que quitar un acceso sigue
// siendo inmediato. Los minutos solo cuentan si alguien edita la base a mano.
//
// Vive en este proceso. Con varias instancias, cada una debe avisar a las
// demás al vaciarla: docs/decisiones/0009-memoria-de-accesos.md
type memoria struct {
	dura     time.Duration
	mu       sync.Mutex
	version  uint64 // sube al vaciar
	sesiones map[string]recordada
}

type recordada struct {
	sesion  sesion
	hasta   time.Time
	accesos map[string]anfitrion.Acceso // por dirección de la empresa
}

func nuevaMemoria(dura time.Duration) *memoria {
	return &memoria{dura: dura, sesiones: map[string]recordada{}}
}

// leer devuelve la sesión, si se recuerda, y la versión que hay que entregar
// al guardar lo que se lea de la base a partir de ahora.
func (m *memoria) leer(huella []byte) (*sesion, uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.sesiones[string(huella)]
	if !ok || !time.Now().Before(r.hasta) {
		return nil, m.version
	}
	return &r.sesion, m.version
}

// guardar recuerda la sesión como máximo lo que le queda de vida. No lo hace
// si la memoria se vació desde que se leyó: podría ser un dato ya cambiado.
func (m *memoria) guardar(s sesion, queda time.Duration, version uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if version == m.version {
		m.sesiones[string(s.huella)] = recordada{s, time.Now().Add(min(queda, m.dura)), map[string]anfitrion.Acceso{}}
	}
}

// acceso y guardarAcceso hacen lo mismo con una empresa. El acceso vence
// junto con la sesión. Quien lo recibe no debe modificar sus mapas.
func (m *memoria) acceso(huella []byte, slug string) (a anfitrion.Acceso, ok bool, version uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, hay := m.sesiones[string(huella)]; hay && time.Now().Before(r.hasta) {
		a, ok = r.accesos[slug]
	}
	return a, ok, m.version
}

func (m *memoria) guardarAcceso(huella []byte, slug string, a anfitrion.Acceso, version uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, hay := m.sesiones[string(huella)]; hay && version == m.version {
		r.accesos[slug] = a
	}
}

// vaciar olvida todo. Los cambios de equipo son raros y volver a leer cuesta
// dos consultas por sesión, así que no hace falta buscar a quién afecta cada uno.
func (m *memoria) vaciar() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.version++
	clear(m.sesiones)
}

// limpiar suelta la memoria de las sesiones que ya vencieron.
func (m *memoria) limpiar() {
	m.mu.Lock()
	defer m.mu.Unlock()
	ahora := time.Now()
	maps.DeleteFunc(m.sesiones, func(_ string, r recordada) bool { return !ahora.Before(r.hasta) })
}
