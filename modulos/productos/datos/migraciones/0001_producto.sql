CREATE TABLE productos.producto (
  tenant_id  uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id         uuid NOT NULL DEFAULT uuidv7(),
  sku        text NOT NULL,
  nombre     text NOT NULL,
  precio     numeric(12,2) NOT NULL CHECK (precio >= 0),
  creado_por uuid NOT NULL,
  creado_en  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT producto_sku UNIQUE (tenant_id, sku)
);
SELECT sdk.aislar('productos.producto');
