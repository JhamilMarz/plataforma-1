# Dental

## Para qué sirve
Llevar una clínica dental de una o varias especialidades: agenda, historia
clínica, odontograma, presupuestos, cobros, caja y reportes. Sirve a quien
atiende solo y a un equipo, con los mismos pasos.

## Recorrido
Cita, atención, cobro. «Terminar atención» hace en un paso todo lo que sigue:
escribe la historia, marca lo hecho del presupuesto, actualiza el odontograma,
cierra la cita y deja la fecha del próximo control.

## Entidades
- Ajustes: horario, especialidades y sillones. La moneda y la zona horaria son
  las de la empresa.
- Especialista: quien atiende, con su matrícula y su comisión.
- Tratamiento: precio, duración y qué cambia en el odontograma.
- Paciente y sus antecedentes médicos.
- Cita: programada, confirmada, en sala, atendida, no asistió o cancelada.
- Evolución: una atención escrita en la historia clínica.
- Hallazgo: una marca del odontograma, con numeración FDI.
- Presupuesto y sus líneas: por responder, aprobado, rechazado o cerrado.
- Caja: el turno de una persona que cobra.
- Movimiento: pago, devolución, gasto u otro ingreso. El de un paciente es
  también su recibo.
- Archivo: radiografía, foto, documento o consentimiento, en JPG, PNG o PDF.

## Reglas
### Agenda
- Un especialista no tiene dos citas a la misma hora.
- Con sillones configurados, no hay más citas a la vez que sillones. Con 0 no se
  controlan. Una cita cancelada o a la que no asistieron no ocupa.
- Una cita ya atendida no se mueve.

### Historia clínica
- Una atención no se edita ni se borra: se anula con su motivo. Anularla deshace
  lo que cambió en el odontograma, el presupuesto y la cita.
- Quitar una marca del odontograma conserva la fila, para saber que existió.
- Lo hecho fuera de un presupuesto crea uno propio, ya aprobado («Atención»).
- Recepción y caja no ven la historia, los antecedentes ni los archivos.

### Dinero
- Sin cuotas, el paciente debe lo realizado. Con cuotas debe el pago inicial
  desde que aprueba, y cada cuota desde su fecha, aunque el trabajo siga.
- Su saldo es lo que ya corresponde pagar menos lo pagado. Si es negativo, es un
  adelanto a favor.
- La última cuota ajusta los centavos.
- Un presupuesto cerrado debe solo lo realizado, también si tenía cuotas.
- Solo se modifica un presupuesto por responder. Un aprobado vuelve a ese estado
  si todavía no se hizo nada.
- El efectivo exige una caja abierta. Cada persona tiene la suya.
- Un movimiento se anula, no se borra. Con la caja ya cerrada no se puede.
- No sale más efectivo del que hay, ni se devuelve más de lo que se pagó.
- La comisión se calcula sobre lo realizado, no sobre lo cobrado.

## Especialidades
Se encienden en Ajustes: odontología general, ortodoncia, cirugía e implantes,
estética y medicina capilar. Cambian los tratamientos que se proponen y si se
muestra el odontograma. Las dos últimas avisan que la norma de cada país define
quién puede hacerlas.

## Fuera de alcance
- Facturas fiscales, seguros y recetas con firma electrónica.
- Imágenes DICOM y tomografías.
- Enviar mensajes solo: los de WhatsApp se abren escritos y la persona los envía.
- Por agregar, en este orden: ficha de ortodoncia, trabajos de laboratorio,
  periodontograma, firma de consentimientos y varias sedes.

## Decisiones
- Los sillones son una cantidad y no se eligen en cada cita: evita un paso y
  resuelve el choque. Elegir uno por nombre se agrega si una clínica lo pide.
- Los estados de cuenta no se guardan: las vistas `plan` y `cuenta` los calculan
  de las líneas, las cuotas y los pagos, así que nunca se contradicen.
- Con varias sedes, la sede iría en cita, caja, movimiento y presupuesto. El
  paciente y su historia son de toda la empresa.
- Los textos dicen «especialista» y no «dentista», porque también atienden
  ortodoncistas, cirujanos y médicos.
- La radiografía de `muestras/` es un dibujo. El repositorio es público: nunca se
  agregan imágenes ni datos de pacientes.
