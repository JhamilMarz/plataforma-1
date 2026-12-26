-- Acceso temporal de un super admin a los datos de una empresa.
CREATE TABLE plataforma.soporte (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  tenant_id  uuid NOT NULL REFERENCES plataforma.tenant,
  usuario_id uuid NOT NULL REFERENCES plataforma.usuario,
  motivo     text NOT NULL,
  desde      timestamptz NOT NULL DEFAULT now(),
  hasta      timestamptz NOT NULL
);
CREATE INDEX ON plataforma.soporte (tenant_id, hasta);
GRANT SELECT, INSERT, UPDATE ON plataforma.soporte TO plataforma_app;

-- La sesión de Demo no pasa por Keycloak, así que no tiene refresh.
ALTER TABLE plataforma.sesion ALTER COLUMN refresh DROP NOT NULL;

-- La empresa de demostración nace apagada. El super admin la enciende y elige
-- sus módulos, como en cualquier otra. Todas las visitas comparten la cuenta.
ALTER TABLE plataforma.tenant ADD COLUMN demo boolean NOT NULL DEFAULT false,
  ADD COLUMN reiniciada_en timestamptz; -- solo en la de demostración
CREATE UNIQUE INDEX tenant_demo ON plataforma.tenant (demo) WHERE demo;
ALTER TABLE plataforma.usuario ADD COLUMN demo boolean NOT NULL DEFAULT false;
CREATE UNIQUE INDEX usuario_demo ON plataforma.usuario (demo) WHERE demo;

WITH t AS (INSERT INTO plataforma.tenant (slug, nombre, activa, demo) VALUES ('demo', 'Empresa de demostración', false, true) RETURNING id),
  u AS (INSERT INTO plataforma.usuario (correo, nombre, demo) VALUES ('visita@demo.invalid', 'Visita', true) RETURNING id),
  r AS (INSERT INTO plataforma.rol (tenant_id, nombre) SELECT id, 'Demo' FROM t RETURNING tenant_id, id),
  m AS (INSERT INTO plataforma.membresia (tenant_id, usuario_id) SELECT t.id, u.id FROM t, u RETURNING tenant_id, usuario_id)
INSERT INTO plataforma.membresia_rol (tenant_id, usuario_id, rol_id) SELECT m.tenant_id, m.usuario_id, r.id FROM m, r;
