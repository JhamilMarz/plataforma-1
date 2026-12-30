-- Una fila por empresa. También lleva la numeración de casos y cotizaciones.
CREATE TABLE crm.ajuste (
  tenant_id         uuid NOT NULL DEFAULT sdk.tenant_actual(),
  moneda            text NOT NULL DEFAULT '$',
  codigo_pais       text NOT NULL DEFAULT '',
  dias_cotizacion   integer NOT NULL DEFAULT 3 CHECK (dias_cotizacion >= 0),
  dias_inactivo     integer NOT NULL DEFAULT 90 CHECK (dias_inactivo >= 0),
  plantillas        jsonb NOT NULL DEFAULT '[]', -- siempre se leen y se guardan juntas
  ultimo_caso       integer NOT NULL DEFAULT 0,
  ultima_cotizacion integer NOT NULL DEFAULT 0,
  PRIMARY KEY (tenant_id)
);
SELECT sdk.aislar('crm.ajuste');

CREATE TABLE crm.integrante (
  tenant_id  uuid NOT NULL DEFAULT sdk.tenant_actual(),
  usuario_id uuid NOT NULL,
  nombre     text NOT NULL,
  meta       numeric(14,2) NOT NULL DEFAULT 0 CHECK (meta >= 0),
  activo     boolean NOT NULL DEFAULT true,
  creado_en  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, usuario_id)
);
SELECT sdk.aislar('crm.integrante');

CREATE TABLE crm.etapa (
  tenant_id    uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id           uuid NOT NULL DEFAULT uuidv7(),
  nombre       text NOT NULL,
  orden        integer NOT NULL,
  probabilidad integer NOT NULL CHECK (probabilidad BETWEEN 0 AND 100),
  PRIMARY KEY (tenant_id, id)
);
SELECT sdk.aislar('crm.etapa');

CREATE TABLE crm.contacto (
  tenant_id  uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id         uuid NOT NULL DEFAULT uuidv7(),
  nombre     text NOT NULL,
  empresa    text NOT NULL,
  cargo      text NOT NULL,
  telefono   text NOT NULL,
  correo     text NOT NULL,
  origen     text NOT NULL,
  notas      text NOT NULL,
  creado_por uuid NOT NULL,
  creado_en  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id)
);
SELECT sdk.aislar('crm.contacto');

CREATE TABLE crm.oportunidad (
  tenant_id       uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id              uuid NOT NULL DEFAULT uuidv7(),
  titulo          text NOT NULL,
  contacto_id     uuid NOT NULL,
  monto           numeric(14,2) NOT NULL CHECK (monto >= 0),
  etapa_id        uuid NOT NULL,
  etapa_desde     timestamptz NOT NULL DEFAULT now(),
  cierre_previsto date,
  responsable     uuid NOT NULL,
  estado          text NOT NULL DEFAULT 'abierta' CHECK (estado IN ('abierta', 'ganada', 'perdida')),
  motivo          text NOT NULL DEFAULT '',
  cerrada_el      date,
  espera_desde    timestamptz, -- el cliente escribió y nadie le respondió
  respuesta_min   integer,     -- cuánto esperó la primera respuesta
  creado_por      uuid NOT NULL,
  creado_en       timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  CHECK ((estado = 'abierta') = (cerrada_el IS NULL)),
  CHECK (estado = 'abierta' OR espera_desde IS NULL),
  CONSTRAINT oportunidad_contacto FOREIGN KEY (tenant_id, contacto_id) REFERENCES crm.contacto (tenant_id, id),
  CONSTRAINT oportunidad_etapa FOREIGN KEY (tenant_id, etapa_id) REFERENCES crm.etapa (tenant_id, id),
  CONSTRAINT oportunidad_responsable FOREIGN KEY (tenant_id, responsable) REFERENCES crm.integrante (tenant_id, usuario_id)
);
CREATE INDEX ON crm.oportunidad (tenant_id, contacto_id);
CREATE INDEX ON crm.oportunidad (tenant_id, etapa_id);
CREATE INDEX ON crm.oportunidad (tenant_id, responsable, estado);
CREATE INDEX ON crm.oportunidad (tenant_id, cerrada_el) WHERE cerrada_el IS NOT NULL;
CREATE INDEX ON crm.oportunidad (tenant_id, espera_desde) WHERE espera_desde IS NOT NULL;
SELECT sdk.aislar('crm.oportunidad');

CREATE TABLE crm.cotizacion (
  tenant_id      uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id             uuid NOT NULL DEFAULT uuidv7(),
  numero         integer NOT NULL,
  oportunidad_id uuid NOT NULL,
  estado         text NOT NULL DEFAULT 'borrador' CHECK (estado IN ('borrador', 'enviada', 'aceptada', 'rechazada')),
  fecha          date NOT NULL,
  vence          date,
  lineas         jsonb NOT NULL, -- siempre se leen y se guardan juntas
  descuento      numeric(5,2) NOT NULL CHECK (descuento BETWEEN 0 AND 100),
  subtotal       numeric(14,2) NOT NULL,
  total          numeric(14,2) NOT NULL,
  nota           text NOT NULL,
  creado_por     uuid NOT NULL,
  creado_en      timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT cotizacion_numero UNIQUE (tenant_id, numero),
  FOREIGN KEY (tenant_id, oportunidad_id) REFERENCES crm.oportunidad (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX ON crm.cotizacion (tenant_id, oportunidad_id);
CREATE UNIQUE INDEX cotizacion_aceptada ON crm.cotizacion (tenant_id, oportunidad_id) WHERE estado = 'aceptada';
SELECT sdk.aislar('crm.cotizacion');

CREATE TABLE crm.caso (
  tenant_id   uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id          uuid NOT NULL DEFAULT uuidv7(),
  numero      integer NOT NULL,
  asunto      text NOT NULL,
  descripcion text NOT NULL,
  contacto_id uuid NOT NULL,
  prioridad   text NOT NULL CHECK (prioridad IN ('baja', 'normal', 'alta')),
  estado      text NOT NULL DEFAULT 'nuevo' CHECK (estado IN ('nuevo', 'en_curso', 'esperando', 'resuelto')),
  responsable uuid,
  resuelto_en timestamptz,
  creado_por  uuid NOT NULL,
  creado_en   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  CHECK ((estado = 'resuelto') = (resuelto_en IS NOT NULL)),
  CONSTRAINT caso_numero UNIQUE (tenant_id, numero),
  CONSTRAINT caso_contacto FOREIGN KEY (tenant_id, contacto_id) REFERENCES crm.contacto (tenant_id, id),
  CONSTRAINT caso_responsable FOREIGN KEY (tenant_id, responsable) REFERENCES crm.integrante (tenant_id, usuario_id)
);
CREATE INDEX ON crm.caso (tenant_id, contacto_id);
CREATE INDEX ON crm.caso (tenant_id, responsable, estado);
SELECT sdk.aislar('crm.caso');

CREATE TABLE crm.tarea (
  tenant_id      uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id             uuid NOT NULL DEFAULT uuidv7(),
  titulo         text NOT NULL,
  tipo           text NOT NULL CHECK (tipo IN ('tarea', 'llamada', 'mensaje', 'reunion')),
  vence          date NOT NULL,
  hora           text NOT NULL,
  responsable    uuid NOT NULL,
  contacto_id    uuid,
  oportunidad_id uuid,
  caso_id        uuid,
  cotizacion_id  uuid, -- la que recuerda, si la creó el sistema
  hecha_en       timestamptz,
  creado_por     uuid NOT NULL,
  creado_en      timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  CHECK (num_nonnulls(oportunidad_id, caso_id) = 0 OR contacto_id IS NOT NULL),
  CONSTRAINT tarea_responsable FOREIGN KEY (tenant_id, responsable) REFERENCES crm.integrante (tenant_id, usuario_id),
  FOREIGN KEY (tenant_id, contacto_id) REFERENCES crm.contacto (tenant_id, id) ON DELETE CASCADE,
  FOREIGN KEY (tenant_id, oportunidad_id) REFERENCES crm.oportunidad (tenant_id, id) ON DELETE CASCADE,
  FOREIGN KEY (tenant_id, caso_id) REFERENCES crm.caso (tenant_id, id) ON DELETE CASCADE,
  FOREIGN KEY (tenant_id, cotizacion_id) REFERENCES crm.cotizacion (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX ON crm.tarea (tenant_id, responsable, vence) WHERE hecha_en IS NULL;
CREATE INDEX ON crm.tarea (tenant_id, contacto_id);
CREATE INDEX ON crm.tarea (tenant_id, oportunidad_id);
CREATE INDEX ON crm.tarea (tenant_id, caso_id);
CREATE INDEX ON crm.tarea (tenant_id, cotizacion_id) WHERE cotizacion_id IS NOT NULL;
SELECT sdk.aislar('crm.tarea');

CREATE TABLE crm.seguimiento (
  tenant_id      uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id             uuid NOT NULL DEFAULT uuidv7(),
  tipo           text NOT NULL CHECK (tipo IN ('nota', 'tarea', 'llamada', 'mensaje', 'reunion', 'cambio')),
  texto          text NOT NULL,
  contacto_id    uuid NOT NULL,
  oportunidad_id uuid,
  caso_id        uuid,
  tarea_id       uuid, -- la que lo generó, si fue una tarea terminada
  creado_por     uuid NOT NULL,
  creado_en      timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  FOREIGN KEY (tenant_id, contacto_id) REFERENCES crm.contacto (tenant_id, id) ON DELETE CASCADE,
  FOREIGN KEY (tenant_id, oportunidad_id) REFERENCES crm.oportunidad (tenant_id, id) ON DELETE CASCADE,
  FOREIGN KEY (tenant_id, caso_id) REFERENCES crm.caso (tenant_id, id) ON DELETE CASCADE,
  FOREIGN KEY (tenant_id, tarea_id) REFERENCES crm.tarea (tenant_id, id) ON DELETE SET NULL (tarea_id)
);
CREATE INDEX ON crm.seguimiento (tenant_id, contacto_id, id DESC);
CREATE INDEX ON crm.seguimiento (tenant_id, oportunidad_id);
CREATE INDEX ON crm.seguimiento (tenant_id, caso_id);
CREATE INDEX ON crm.seguimiento (tenant_id, tarea_id);
SELECT sdk.aislar('crm.seguimiento');
