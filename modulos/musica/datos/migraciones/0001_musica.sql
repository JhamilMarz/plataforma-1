-- El id de una canción es también el de su archivo de audio.
CREATE TABLE musica.cancion (
  tenant_id     uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id            uuid NOT NULL DEFAULT uuidv7(),
  titulo        text NOT NULL,
  artista       text NOT NULL,
  album         text NOT NULL,
  artista_album text NOT NULL,
  pista         integer NOT NULL,
  anio          integer NOT NULL,
  genero        text NOT NULL,
  duracion_ms   integer NOT NULL CHECK (duracion_ms > 0),
  kbps          integer NOT NULL,
  tamano        bigint NOT NULL,
  huella        text NOT NULL,
  portada       uuid,
  ejemplo       smallint, -- las de muestra vienen con el programa y no ocupan espacio
  creado_por    uuid NOT NULL,
  creado_en     timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT cancion_huella UNIQUE (tenant_id, huella)
);
SELECT sdk.aislar('musica.cancion');

CREATE TABLE musica.favorita (
  tenant_id  uuid NOT NULL DEFAULT sdk.tenant_actual(),
  usuario_id uuid NOT NULL,
  cancion_id uuid NOT NULL,
  creado_en  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, usuario_id, cancion_id),
  FOREIGN KEY (tenant_id, cancion_id) REFERENCES musica.cancion (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX ON musica.favorita (tenant_id, cancion_id);
SELECT sdk.aislar('musica.favorita');

-- Un resumen por persona y canción, para que no crezca con cada reproducción.
CREATE TABLE musica.reproduccion (
  tenant_id  uuid NOT NULL DEFAULT sdk.tenant_actual(),
  usuario_id uuid NOT NULL,
  cancion_id uuid NOT NULL,
  veces      integer NOT NULL DEFAULT 1,
  ultima     timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, usuario_id, cancion_id),
  FOREIGN KEY (tenant_id, cancion_id) REFERENCES musica.cancion (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX ON musica.reproduccion (tenant_id, cancion_id);
SELECT sdk.aislar('musica.reproduccion');

CREATE TABLE musica.lista (
  tenant_id   uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id          uuid NOT NULL DEFAULT uuidv7(),
  usuario_id  uuid NOT NULL,
  nombre      text NOT NULL,
  descripcion text NOT NULL,
  creado_en   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id)
);
CREATE INDEX ON musica.lista (tenant_id, usuario_id);
SELECT sdk.aislar('musica.lista');

CREATE TABLE musica.lista_cancion (
  tenant_id  uuid NOT NULL DEFAULT sdk.tenant_actual(),
  lista_id   uuid NOT NULL,
  cancion_id uuid NOT NULL,
  posicion   integer NOT NULL,
  PRIMARY KEY (tenant_id, lista_id, cancion_id),
  FOREIGN KEY (tenant_id, lista_id) REFERENCES musica.lista (tenant_id, id) ON DELETE CASCADE,
  FOREIGN KEY (tenant_id, cancion_id) REFERENCES musica.cancion (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX ON musica.lista_cancion (tenant_id, cancion_id);
SELECT sdk.aislar('musica.lista_cancion');
