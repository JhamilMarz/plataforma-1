-- La moneda y la zona horaria son las de la empresa y las entrega la plataforma.
-- La zona se conserva como copia, para las vistas de cuentas.
ALTER TABLE dental.ajustes DROP COLUMN moneda, ALTER COLUMN codigo_pais SET DEFAULT '';
UPDATE dental.ajustes SET codigo_pais = '' WHERE NOT guardado;
