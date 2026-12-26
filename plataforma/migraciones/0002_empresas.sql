-- Empresas, quién pertenece a cada una y qué puede hacer. Las claves foráneas
-- incluyen tenant_id: PostgreSQL impide asignar un rol de otra empresa.

CREATE TABLE plataforma.tenant (
  id        uuid PRIMARY KEY DEFAULT uuidv7(),
  slug      text NOT NULL CONSTRAINT tenant_slug UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND length(slug) BETWEEN 2 AND 40),
  nombre    text NOT NULL,
  activa    boolean NOT NULL DEFAULT true,
  creada_en timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE plataforma.tenant_modulo (
  tenant_id   uuid NOT NULL REFERENCES plataforma.tenant,
  modulo      text NOT NULL,
  activado_en timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, modulo)
);

CREATE TABLE plataforma.rol (
  tenant_id  uuid NOT NULL REFERENCES plataforma.tenant,
  id         uuid NOT NULL DEFAULT uuidv7(),
  nombre     text NOT NULL,
  -- Administra el equipo y tiene todos los permisos de los módulos activos.
  -- Cada empresa tiene uno, que no se modifica.
  administra boolean NOT NULL DEFAULT false,
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT rol_nombre UNIQUE (tenant_id, nombre)
);
CREATE UNIQUE INDEX rol_administra ON plataforma.rol (tenant_id) WHERE administra;

CREATE TABLE plataforma.rol_permiso (
  tenant_id uuid NOT NULL,
  rol_id    uuid NOT NULL,
  permiso   text NOT NULL,
  PRIMARY KEY (tenant_id, rol_id, permiso),
  FOREIGN KEY (tenant_id, rol_id) REFERENCES plataforma.rol ON DELETE CASCADE
);

CREATE TABLE plataforma.membresia (
  tenant_id  uuid NOT NULL REFERENCES plataforma.tenant,
  usuario_id uuid NOT NULL REFERENCES plataforma.usuario,
  desde      timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, usuario_id)
);
CREATE INDEX ON plataforma.membresia (usuario_id);

CREATE TABLE plataforma.membresia_rol (
  tenant_id  uuid NOT NULL,
  usuario_id uuid NOT NULL,
  rol_id     uuid NOT NULL,
  PRIMARY KEY (tenant_id, usuario_id, rol_id),
  FOREIGN KEY (tenant_id, usuario_id) REFERENCES plataforma.membresia ON DELETE CASCADE,
  CONSTRAINT membresia_rol_rol FOREIGN KEY (tenant_id, rol_id) REFERENCES plataforma.rol
);
CREATE INDEX ON plataforma.membresia_rol (tenant_id, rol_id);

-- NULL en la invitación de un super admin.
ALTER TABLE plataforma.invitacion ADD COLUMN tenant_id uuid REFERENCES plataforma.tenant,
  ADD CONSTRAINT invitacion_tenant UNIQUE (tenant_id, id);
CREATE TABLE plataforma.invitacion_rol (
  tenant_id     uuid NOT NULL,
  invitacion_id uuid NOT NULL,
  rol_id        uuid NOT NULL,
  PRIMARY KEY (tenant_id, invitacion_id, rol_id),
  FOREIGN KEY (tenant_id, invitacion_id) REFERENCES plataforma.invitacion (tenant_id, id),
  CONSTRAINT invitacion_rol_rol FOREIGN KEY (tenant_id, rol_id) REFERENCES plataforma.rol ON DELETE CASCADE
);

ALTER TABLE plataforma.auditoria ADD COLUMN tenant_id uuid;
CREATE INDEX ON plataforma.auditoria (tenant_id, id);

GRANT SELECT, INSERT, UPDATE ON plataforma.tenant TO plataforma_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON plataforma.tenant_modulo, plataforma.rol, plataforma.rol_permiso,
  plataforma.membresia, plataforma.membresia_rol, plataforma.invitacion_rol TO plataforma_app;
