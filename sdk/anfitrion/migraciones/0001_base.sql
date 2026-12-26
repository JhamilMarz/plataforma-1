-- Base común a la plataforma y al modo aislado.

-- Empresa de la transacción actual, o NULL si no se fijó ninguna. Con NULL
-- las políticas no muestran ni aceptan filas.
CREATE FUNCTION sdk.tenant_actual() RETURNS uuid
LANGUAGE sql STABLE PARALLEL SAFE
RETURN nullif(current_setting('plataforma.tenant_id', true), '')::uuid;

-- Aísla una tabla por empresa. Toda migración la llama después de crear una
-- tabla: SELECT sdk.aislar('productos.producto');
CREATE FUNCTION sdk.aislar(tabla regclass) RETURNS void
LANGUAGE plpgsql AS $$
BEGIN
  EXECUTE format('ALTER TABLE %s ENABLE ROW LEVEL SECURITY', tabla);
  EXECUTE format('ALTER TABLE %s FORCE ROW LEVEL SECURITY', tabla);
  EXECUTE format(
    'CREATE POLICY por_tenant ON %s USING (tenant_id = sdk.tenant_actual()) WITH CHECK (tenant_id = sdk.tenant_actual())',
    tabla);
END $$;
REVOKE EXECUTE ON FUNCTION sdk.aislar(regclass) FROM PUBLIC;

-- Quién cambió qué y cuándo. Los módulos solo pueden agregar filas.
CREATE TABLE sdk.auditoria (
  tenant_id  uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id         uuid NOT NULL DEFAULT uuidv7(),
  usuario_id uuid NOT NULL,
  modulo     text NOT NULL,
  accion     text NOT NULL,
  objeto     text NOT NULL,
  detalle    jsonb NOT NULL DEFAULT '{}',
  creado_en  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id)
);
SELECT sdk.aislar('sdk.auditoria');
