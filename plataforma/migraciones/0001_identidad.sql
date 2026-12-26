-- Personas, sesiones e invitaciones. Son de toda la plataforma, no de una
-- empresa. Los módulos no pueden leer este esquema.

CREATE TABLE plataforma.usuario (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  correo      text NOT NULL CONSTRAINT usuario_correo UNIQUE CHECK (correo = lower(correo)),
  nombre      text NOT NULL,
  super_admin boolean NOT NULL DEFAULT false,
  activo      boolean NOT NULL DEFAULT true,
  creado_en   timestamptz NOT NULL DEFAULT now()
);

-- Une a la persona con su cuenta de Keycloak. Los módulos solo conocen
-- usuario.id, así que cambiar de proveedor no altera sus datos.
CREATE TABLE plataforma.identidad (
  emisor     text NOT NULL,
  sujeto     text NOT NULL,
  usuario_id uuid NOT NULL REFERENCES plataforma.usuario,
  PRIMARY KEY (emisor, sujeto),
  UNIQUE (usuario_id, emisor)
);

CREATE TABLE plataforma.sesion (
  huella       bytea PRIMARY KEY, -- SHA-256 de la cookie
  usuario_id   uuid NOT NULL REFERENCES plataforma.usuario,
  doble_factor boolean NOT NULL,
  refresh      bytea NOT NULL,    -- cifrado con CLAVE_SESIONES
  renovar_en   timestamptz NOT NULL,
  creada_en    timestamptz NOT NULL DEFAULT now(),
  vista_en     timestamptz NOT NULL DEFAULT now(),
  inactividad  interval NOT NULL,
  vence_en     timestamptz NOT NULL
);
CREATE INDEX ON plataforma.sesion (usuario_id);
CREATE INDEX ON plataforma.sesion (vence_en);

CREATE TABLE plataforma.invitacion (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  huella      bytea NOT NULL UNIQUE, -- SHA-256 del código del enlace
  correo      text NOT NULL CHECK (correo = lower(correo)),
  super_admin boolean NOT NULL DEFAULT false,
  creada_por  uuid REFERENCES plataforma.usuario, -- NULL si se creó en la terminal
  creada_en   timestamptz NOT NULL DEFAULT now(),
  vence_en    timestamptz NOT NULL,
  aceptada_en timestamptz
);
CREATE INDEX ON plataforma.invitacion (correo);

-- Qué pasó en la plataforma. Lo que ocurre dentro de un módulo va en
-- sdk.auditoria.
CREATE TABLE plataforma.auditoria (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  usuario_id uuid,
  accion     text NOT NULL,
  objeto     text NOT NULL DEFAULT '',
  detalle    jsonb NOT NULL DEFAULT '{}',
  creado_en  timestamptz NOT NULL DEFAULT now()
);

GRANT SELECT, INSERT, UPDATE ON plataforma.usuario TO plataforma_app;
GRANT SELECT, INSERT ON plataforma.identidad TO plataforma_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON plataforma.sesion TO plataforma_app;
GRANT SELECT, INSERT, UPDATE ON plataforma.invitacion TO plataforma_app;
GRANT SELECT, INSERT ON plataforma.auditoria TO plataforma_app;
