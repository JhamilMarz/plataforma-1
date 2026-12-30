<script lang="ts">
  import type { ContextoModulo } from '@plataforma/ui'
  import Ordenes from './Ordenes.svelte'
  let { m }: { m: ContextoModulo } = $props()
</script>

<Ordenes {m} tipo="compra" />
