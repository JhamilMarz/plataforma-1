-- Días que vale un presupuesto. 0: no vence.
ALTER TABLE dental.ajustes ADD COLUMN validez smallint NOT NULL DEFAULT 30 CHECK (validez BETWEEN 0 AND 365);

-- vence es NULL si no vence, y en los que se crearon antes de este cambio.
ALTER TABLE dental.presupuesto ADD COLUMN vence date, ADD COLUMN motivo_rechazo text NOT NULL DEFAULT '';

ALTER TABLE dental.cita ADD COLUMN motivo_cancelacion text NOT NULL DEFAULT '';

-- Líneas que esta atención avanzó sin terminar, como un conducto en dos sesiones.
ALTER TABLE dental.evolucion ADD COLUMN avances uuid[] NOT NULL DEFAULT '{}';

-- Lo que el paciente debía después de este movimiento, para su recibo. NULL en
-- los anteriores a este cambio.
ALTER TABLE dental.movimiento ADD COLUMN saldo numeric(12,2);

-- Efectivo que se saca al cerrar. El resto queda para el próximo turno.
ALTER TABLE dental.caja ADD COLUMN retiro numeric(12,2) NOT NULL DEFAULT 0 CHECK (retiro >= 0);
