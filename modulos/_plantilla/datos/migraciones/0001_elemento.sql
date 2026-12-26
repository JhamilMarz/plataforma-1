CREATE TABLE plantilla.elemento (
  tenant_id  uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id         uuid NOT NULL DEFAULT uuidv7(),
  nombre     text NOT NULL,
  creado_por uuid NOT NULL,
  creado_en  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id)
);
SELECT sdk.aislar('plantilla.elemento');
