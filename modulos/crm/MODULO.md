# CRM

## Para qué sirve
Vender y atender clientes en equipo: quién es el cliente, qué quiere comprar, qué
toca hacer hoy, qué reclamos están abiertos y quién se ocupa de cada cosa.

## Flujo
1. Casi todo empieza con un mensaje de WhatsApp, Instagram o Facebook. Se anota
   por dónde llegó y si falta responderle, y se responde con un mensaje listo.
2. Venta: se registra lo que el cliente quiere, con el cliente nuevo en el mismo
   paso. Avanza por etapas, siempre con una próxima tarea, y puede llevar
   cotizaciones. Termina ganada o perdida.
3. Atención: un caso entra a la cola, alguien lo atiende y lo resuelve.
4. Equipo: quien dirige ve la carga de cada persona, asigna y reparte.

## Entidades
- Contacto: el cliente. Su empresa es un texto, no otra ficha.
- Oportunidad: una venta en curso o cerrada. En pantalla se llama «venta».
- Etapa: columna del tablero, con su probabilidad de ganar.
- Cotización: líneas, descuento y vencimiento, dentro de una venta.
- Caso: una consulta o un reclamo. Tarea: algo por hacer, con fecha.
- Seguimiento: la historia. Se escribe a mano o la agrega el sistema.
- Integrante: persona del equipo, con su meta mensual. Ajuste: código
  de país, avisos, mensajes listos y numeración.

## Quién ve qué
- Los contactos y sus notas sueltas son de toda la empresa, para no duplicarlos.
- Ventas, cotizaciones y casos los ve su responsable. Una tarea, además, quien la
  creó. Lo que cuelga de una venta o un caso se ve solo si se ve esa venta o caso.
- `crm.equipo` ve todo y es el único que asigna a otra persona.
- Un caso sin responsable lo ven todos, porque está en la cola.

## Reglas
- Entra al equipo toda persona con acceso al CRM, aunque aún no lo haya abierto.
  Quien deja la empresa se marca inactivo a mano. No se asigna trabajo a alguien inactivo. Traspasar pasa a otra persona las ventas abiertas,
  las tareas pendientes y los casos sin resolver, y no toca lo ya cerrado.
- Una venta nueva empieza en la primera etapa, si no se elige otra.
- Una venta «espera respuesta» desde que se anota que el cliente escribió. Deja de
  esperar al registrar un mensaje, una llamada o una reunión con él, enviar una
  cotización o cerrarla. Una nota no cuenta, y hablar de un caso tampoco.
- Una venta cerrada no se modifica ni se cotiza. Moverla a una etapa la reabre.
- Perder una venta exige un motivo de la lista. La fecha de cierre no es futura.
- Aceptar una cotización gana la venta, con el total como monto. Una cotización
  aceptada o rechazada no se modifica, y una venta tiene una sola aceptada:
  reabrir la venta deja la aceptada como enviada.
- Enviar una cotización agenda preguntar por ella a los 3 días, si la venta no
  tiene ya algo que hacer antes. Ese recordatorio se quita solo si el cliente la
  rechaza o la venta se cierra.
- «Dejó de comprar» quien no compra hace 90 días, no tiene ventas abiertas ni
  tareas, y con quien no se habló en 30 días. Los dos plazos se cambian en Ajustes.
- Importar se salta a quien ya existe: mismo teléfono (últimos 8 números) o correo
  y, sin ninguno de los dos, mismo nombre y empresa. Una fila mala no detiene a las demás.
- Total = suma de cantidad × precio, redondeada por línea, menos el descuento.
- Poner en curso o resolver un caso sin responsable se lo asigna a quien lo hace.
  Si dos lo toman a la vez, el segundo recibe un aviso.
- Terminar una tarea con cliente la agrega a su historia. Deshacerlo la quita.
- Casos y cotizaciones llevan número propio, seguido, por empresa.
- Un contacto con ventas o casos no se elimina. Una etapa con ventas, tampoco.
- Una nota la elimina solo quien la escribió. Las del sistema no se eliminan.
- El dinero viaja como texto ("12.50"). La pantalla envía su fecha (`hoy`), porque
  «hoy» depende de la zona horaria de la persona.

## Pronóstico y porcentajes
- Pronóstico: monto de cada venta abierta por la probabilidad de su etapa.
- Efectividad: ganadas ÷ (ganadas + perdidas) en el periodo.
- Primera respuesta: la mediana, para que una noche sin atender no la distorsione.
- Meta: ganado en el mes ÷ suma de metas de las personas que se miran.

## Fuera de alcance
Facturas, impuestos y cobros; asistencia y sueldos; correo masivo; existencias.

## Decisiones
- La moneda es la de la empresa. El código de país sale de su zona horaria si no
  se escribió otro en Ajustes. `integrante` guarda el nombre para que lo hecho por
  alguien que ya no está siga diciendo quién fue.
- La cotización se imprime desde el navegador, que también la guarda como PDF, y
  se envía por WhatsApp como texto. No hay servicio de mensajes que pagar.
- WhatsApp necesita el teléfono con código de país, como +591 70000000. Si falta,
  se usa el de Ajustes.
- El CRM no recibe mensajes: abre WhatsApp y anota que se escribió. Recibirlos
  pide la conexión oficial de Meta, que cobra por mensaje y necesita guardar
  claves y recibir avisos de fuera, algo que el contrato todavía no permite.
