<!-- El botón redondo de reproducir. -->
<script lang="ts">
  import { Icono } from '@plataforma/ui'
  let { etiqueta, sonando, medida = 3.25, onclick }: { etiqueta: string; sonando: boolean; /** En rem. */ medida?: number; onclick: (e: MouseEvent) => void } = $props()
</script>

<button type="button" style:--medida="{medida}rem" aria-label={sonando ? 'Pausar' : etiqueta} title={sonando ? 'Pausar' : etiqueta} {onclick}>
  <Icono nombre={sonando ? 'pausar' : 'reproducir'} medida={medida * 7.5} lleno />
</button>

<style>
  button { display: grid; place-items: center; flex: none; width: var(--medida); height: var(--medida); padding: 0; border: 0; border-radius: 50%; background: var(--acento); color: var(--sobre-acento); cursor: pointer; transition: scale 0.12s; }
  button:hover { background: var(--acento-fuerte); scale: 1.05; }
  @media (prefers-reduced-motion: reduce) { button { transition: none; } }
</style>
