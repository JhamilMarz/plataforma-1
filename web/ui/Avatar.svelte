<!-- Iniciales de una persona. -->
<script lang="ts">
  let { nombre }: { nombre: string } = $props()
  const iniciales = $derived(nombre.split(/\s+/).filter(Boolean).slice(0, 2).map((p) => [...p][0]).join('').toUpperCase())
</script>

<span data-avatar aria-hidden="true">{iniciales}</span>

<style>
  span {
    display: inline-grid; place-items: center; flex: none; width: 2.125rem; height: 2.125rem; border-radius: 50%;
    background: var(--menu-activo); color: var(--sobre-menu); font-size: 0.8125rem; font-weight: 600;
  }
</style>
