-- Planes, límites y registro de empresas. La demostración compartida sin cuenta
-- se retira: ahora cada empresa se registra y prueba con sus propios datos.
DELETE FROM plataforma.sesion s USING plataforma.usuario u WHERE u.id = s.usuario_id AND u.demo;
DELETE FROM plataforma.membresia m USING plataforma.tenant t WHERE t.id = m.tenant_id AND t.demo;
DELETE FROM plataforma.rol r USING plataforma.tenant t WHERE t.id = r.tenant_id AND t.demo;
DELETE FROM plataforma.tenant_modulo m USING plataforma.tenant t WHERE t.id = m.tenant_id AND t.demo;
DELETE FROM plataforma.soporte s USING plataforma.tenant t WHERE t.id = s.tenant_id AND t.demo;
DELETE FROM plataforma.tenant WHERE demo;
DELETE FROM plataforma.usuario WHERE demo;
ALTER TABLE plataforma.tenant DROP COLUMN demo, DROP COLUMN reiniciada_en;
ALTER TABLE plataforma.usuario DROP COLUMN demo;

-- Un límite NULL es sin límite. Las cantidades se cambian en el panel.
CREATE TABLE plataforma.plan (
  id          text PRIMARY KEY,
  orden       int NOT NULL UNIQUE,
  nombre      text NOT NULL,
  detalle     text NOT NULL,
  dias        int CHECK (dias > 0),   -- cuánto dura; NULL si no vence
  personas    bigint CHECK (personas > 0),
  registros   bigint CHECK (registros > 0),
  movimientos bigint CHECK (movimientos > 0), -- por mes
  espacio_mb  bigint CHECK (espacio_mb > 0)
);
INSERT INTO plataforma.plan VALUES
  ('demo',   1, 'Demo',     'Para probar con los datos de tu negocio', 14,    3,   2000,  1000,  100),
  ('basico', 2, 'Básico',   'Para un negocio pequeño',                 NULL, 10,  20000,  3000,  500),
  ('pro',    3, 'Pro',      'Para un negocio que crece',               NULL, 40, 200000, 20000, 2000),
  ('medida', 4, 'A medida', 'Lo conversamos según lo que necesitas',   NULL, NULL, NULL, NULL,  NULL);

-- Las empresas que ya existían quedan sin límites.
ALTER TABLE plataforma.tenant
  ADD COLUMN plan        text NOT NULL DEFAULT 'medida' REFERENCES plataforma.plan,
  ADD COLUMN vence_en    timestamptz, -- después, los módulos son de solo lectura
  ADD COLUMN plan_pedido text REFERENCES plataforma.plan,
  -- Lo acordado con esta empresa, si es distinto a su plan.
  ADD COLUMN personas    bigint CHECK (personas > 0),
  ADD COLUMN registros   bigint CHECK (registros > 0),
  ADD COLUMN movimientos bigint CHECK (movimientos > 0),
  ADD COLUMN espacio_mb  bigint CHECK (espacio_mb > 0),
  ADD COLUMN moneda      text NOT NULL DEFAULT 'BOB' CHECK (moneda ~ '^[A-Z]{3}$'),
  ADD COLUMN zona        text NOT NULL DEFAULT 'America/La_Paz',
  ADD COLUMN creada_por  uuid REFERENCES plataforma.usuario; -- quien la registró
CREATE INDEX ON plataforma.tenant (creada_por);

-- Módulos que puede elegir quien registra una empresa. Sin ninguno, el registro
-- está cerrado.
CREATE TABLE plataforma.oferta (modulo text PRIMARY KEY);

-- Quien se registra con su correo, hasta que crea su contraseña y entra. Recién
-- entonces existen la persona y la empresa.
CREATE TABLE plataforma.registro (
  emisor   text NOT NULL,
  sujeto   text NOT NULL, -- su cuenta en el proveedor de identidad
  correo   text NOT NULL CHECK (correo = lower(correo)),
  nombre   text NOT NULL,
  empresa  jsonb NOT NULL,
  vence_en timestamptz NOT NULL,
  PRIMARY KEY (emisor, sujeto)
);

GRANT SELECT, UPDATE ON plataforma.plan TO plataforma_app;
GRANT SELECT, INSERT, DELETE ON plataforma.oferta TO plataforma_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON plataforma.registro TO plataforma_app;
