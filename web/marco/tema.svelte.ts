// Tema claro u oscuro. Sin elección, sigue al dispositivo.
const CLAVE = 'tema'
const sistema = matchMedia('(prefers-color-scheme: dark)')

function leer(clave: string) {
  try { return localStorage.getItem(clave) } catch { return null }
}
export function recordar(clave: string, valor: string) {
  try { localStorage.setItem(clave, valor) } catch { /* sin almacenamiento, dura hasta recargar */ }
}

let elegido = $state(leer(CLAVE))
aplicar()

function aplicar() {
  document.documentElement.style.colorScheme = elegido === 'dark' || elegido === 'light' ? elegido : ''
}

export function cambiarTema() {
  const oscuro = elegido ? elegido === 'dark' : sistema.matches
  elegido = oscuro ? 'light' : 'dark'
  recordar(CLAVE, elegido)
  aplicar()
}

export const menuPlegado = () => leer('menu') === 'plegado'
