<script lang="ts">
  import type { ContextoModulo } from '@plataforma/ui'
  import Contactos from './Contactos.svelte'
  let { m }: { m: ContextoModulo } = $props()
</script>

<Contactos {m} tipo="compra" />
