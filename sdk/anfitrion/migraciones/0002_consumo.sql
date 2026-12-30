-- Cuánto usa cada empresa, para compararlo con su plan. Lo mantiene sdk.EnTx
-- al final de cada transacción, así que un módulo no hace nada para contarlo.
-- No usa RLS porque los módulos no tienen permiso para tocarla.
CREATE TABLE sdk.consumo (
  tenant_id   uuid NOT NULL,
  modulo      text NOT NULL,
  registros   bigint NOT NULL,            -- filas guardadas ahora
  mes         date NOT NULL,              -- a qué mes corresponden los movimientos
  movimientos bigint NOT NULL,            -- transacciones auditadas en ese mes
  PRIMARY KEY (tenant_id, modulo)
);
GRANT USAGE ON SCHEMA sdk TO plataforma_app;
GRANT SELECT, INSERT, UPDATE ON sdk.consumo TO plataforma_app;
