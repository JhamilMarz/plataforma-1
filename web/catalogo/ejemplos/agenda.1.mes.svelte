<!-- Agenda: un mes de citas, entregas o vencimientos. Al cambiar de mes se piden sus eventos. En el celular es una lista por día. -->
<script lang="ts">
  import { Agenda, escribirFecha, hoy, notificar } from '@plataforma/ui'
  let mes = $state(hoy())
  // En un módulo, se piden con $effect cuando cambia mes.slice(0, 7).
  const eventos = $derived([3, 3, 9, 14, 14, 14, 14, 22, 27].map((dia, i) => ({
    id: `${mes.slice(0, 7)}-${i}`, fecha: `${mes.slice(0, 7)}-${String(dia).padStart(2, '0')}`, hora: `${String(9 + (i % 8)).padStart(2, '0')}:30`,
    texto: ['Limpieza, Ana Rojas', 'Control, Luis Mamani', 'Entrega a Café del Valle'][i % 3]!, tipo: (['bien', undefined, 'alerta'] as const)[i % 3],
  })))
</script>

<Agenda {eventos} bind:mes alElegir={(e) => notificar(e.texto)} alElegirDia={(d) => notificar(`Nueva cita el ${escribirFecha(d, 'larga')}`)} />
