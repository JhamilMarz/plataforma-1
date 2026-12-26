/** Ubica un elemento con popover junto a otro, sin salirse de la pantalla.
    Uso: <div popover {@attach flotar(() => boton)}>. */
export function flotar(ancla: () => HTMLElement, { lado = 'derecha', ancho = false }: { /** Borde del ancla con el que se alinea. */ lado?: 'izquierda' | 'derecha'; /** Mide igual que el ancla. */ ancho?: boolean } = {}) {
  return (nodo: HTMLElement) => {
    function ubicar() {
      if (!nodo.matches(':popover-open')) return
      const a = ancla().getBoundingClientRect()
      if (ancho) nodo.style.width = `${a.width}px`
      const { offsetWidth: w, offsetHeight: h } = nodo
      const abajo = a.bottom + 4
      const x = lado === 'derecha' ? a.right - w : a.left
      nodo.style.top = `${abajo + h > innerHeight ? Math.max(8, a.top - h - 4) : abajo}px`
      nodo.style.left = `${Math.max(8, Math.min(x, innerWidth - w - 8))}px`
    }
    // Se ubica antes de pintarse, y sigue a su ancla si la página se mueve.
    const alAbrir = (e: Event) => { if ((e as ToggleEvent).newState === 'open') requestAnimationFrame(ubicar) }
    nodo.addEventListener('beforetoggle', alAbrir)
    addEventListener('scroll', ubicar, true)
    addEventListener('resize', ubicar)
    return () => {
      nodo.removeEventListener('beforetoggle', alAbrir)
      removeEventListener('scroll', ubicar, true)
      removeEventListener('resize', ubicar)
    }
  }
}
