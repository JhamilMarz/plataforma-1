-- Texto para buscar sin distinguir mayúsculas ni tildes.
CREATE FUNCTION inventario.plano(t text) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT
RETURN translate(lower(t), 'áàâãäéèêëíìîïóòôõöúùûüñç', 'aaaaaeeeeiiiiooooouuuunc');

CREATE TABLE inventario.almacen (
  tenant_id uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id        uuid NOT NULL DEFAULT uuidv7(),
  nombre    text NOT NULL,
  principal boolean NOT NULL DEFAULT false,
  activo    boolean NOT NULL DEFAULT true,
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT almacen_principal_activo CHECK (activo OR NOT principal)
);
CREATE UNIQUE INDEX almacen_nombre ON inventario.almacen (tenant_id, lower(nombre));
CREATE UNIQUE INDEX almacen_principal ON inventario.almacen (tenant_id) WHERE principal;
SELECT sdk.aislar('inventario.almacen');

-- existencia es la suma de todos los almacenes, y costo el promedio ponderado.
-- Se guardan aquí para listar y filtrar 100.000 productos sin sumar.
CREATE TABLE inventario.articulo (
  tenant_id  uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id         uuid NOT NULL DEFAULT uuidv7(),
  sku        text NOT NULL,
  nombre     text NOT NULL,
  codigo     text NOT NULL DEFAULT '',
  categoria  text NOT NULL DEFAULT '',
  unidad     text NOT NULL DEFAULT 'u',
  precio     numeric(14,2) NOT NULL DEFAULT 0 CHECK (precio >= 0),
  costo      numeric(14,4) NOT NULL DEFAULT 0 CHECK (costo >= 0),
  minimo     numeric(14,3) NOT NULL DEFAULT 0 CHECK (minimo >= 0),
  existencia numeric(16,3) NOT NULL DEFAULT 0 CHECK (existencia >= 0),
  activo     boolean NOT NULL DEFAULT true,
  variante   text NOT NULL DEFAULT '', -- talla o color, ya incluido en el nombre
  grupo_id   uuid, -- el mismo en todas las variantes de un producto
  imagen     uuid,
  imagen_bytes integer NOT NULL DEFAULT 0,
  creado_por uuid NOT NULL,
  creado_en  timestamptz NOT NULL DEFAULT now(),
  busca      text GENERATED ALWAYS AS (inventario.plano(nombre || ' ' || sku || ' ' || codigo || ' ' || categoria)) STORED,
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT articulo_sku UNIQUE (tenant_id, sku)
);
CREATE UNIQUE INDEX articulo_codigo ON inventario.articulo (tenant_id, codigo) WHERE codigo <> '';
CREATE INDEX articulo_grupo ON inventario.articulo (tenant_id, grupo_id) WHERE grupo_id IS NOT NULL;
CREATE INDEX articulo_reponer ON inventario.articulo (tenant_id, id) WHERE activo AND minimo > 0 AND existencia <= minimo;
SELECT sdk.aislar('inventario.articulo');

CREATE TABLE inventario.existencia (
  tenant_id   uuid NOT NULL DEFAULT sdk.tenant_actual(),
  articulo_id uuid NOT NULL,
  almacen_id  uuid NOT NULL,
  cantidad    numeric(16,3) NOT NULL DEFAULT 0 CONSTRAINT existencia_suficiente CHECK (cantidad >= 0),
  PRIMARY KEY (tenant_id, articulo_id, almacen_id),
  FOREIGN KEY (tenant_id, articulo_id) REFERENCES inventario.articulo (tenant_id, id),
  FOREIGN KEY (tenant_id, almacen_id) REFERENCES inventario.almacen (tenant_id, id)
);
SELECT sdk.aislar('inventario.existencia');

CREATE TABLE inventario.contacto (
  tenant_id uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id        uuid NOT NULL DEFAULT uuidv7(),
  tipo      text NOT NULL CHECK (tipo IN ('cliente', 'proveedor')),
  nombre    text NOT NULL,
  documento text NOT NULL DEFAULT '',
  telefono  text NOT NULL DEFAULT '',
  correo    text NOT NULL DEFAULT '',
  direccion text NOT NULL DEFAULT '',
  nota      text NOT NULL DEFAULT '',
  creado_en timestamptz NOT NULL DEFAULT now(),
  busca     text GENERATED ALWAYS AS (inventario.plano(nombre || ' ' || documento || ' ' || telefono)) STORED,
  PRIMARY KEY (tenant_id, id)
);
CREATE INDEX contacto_tipo ON inventario.contacto (tenant_id, tipo, id);
SELECT sdk.aislar('inventario.contacto');

-- Último número usado de cada serie, sin huecos.
CREATE TABLE inventario.numeracion (
  tenant_id uuid NOT NULL DEFAULT sdk.tenant_actual(),
  serie     text NOT NULL,
  ultimo    integer NOT NULL,
  PRIMARY KEY (tenant_id, serie)
);
SELECT sdk.aislar('inventario.numeracion');

-- Ventas y compras: el mismo recorrido, con la mercadería en sentido contrario.
CREATE TABLE inventario.orden (
  tenant_id   uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id          uuid NOT NULL DEFAULT uuidv7(),
  tipo        text NOT NULL CHECK (tipo IN ('venta', 'compra')),
  numero      integer NOT NULL,
  estado      text NOT NULL CHECK (estado IN ('borrador', 'confirmada', 'parcial', 'completa', 'anulada')),
  contacto_id uuid,
  almacen_id  uuid NOT NULL,
  fecha       date NOT NULL,
  nota        text NOT NULL DEFAULT '',
  subtotal    numeric(16,2) NOT NULL DEFAULT 0,
  descuento   numeric(16,2) NOT NULL DEFAULT 0 CHECK (descuento >= 0),
  total       numeric(16,2) GENERATED ALWAYS AS (subtotal - descuento) STORED,
  devuelto    numeric(16,2) NOT NULL DEFAULT 0, -- valor de la mercadería que volvió
  pagado      numeric(16,2) NOT NULL DEFAULT 0, -- suma de sus pagos, menos lo reembolsado
  -- Lo que falta pagar. Negativo es dinero a favor del cliente, o nuestro si es una compra.
  saldo       numeric(16,2) GENERATED ALWAYS AS (CASE estado WHEN 'borrador' THEN 0 WHEN 'anulada' THEN -pagado
                ELSE subtotal - descuento - devuelto - pagado END) STORED,
  version     integer NOT NULL DEFAULT 1,
  clave       uuid NOT NULL, -- la crea la pantalla: repetir el envío no repite la orden
  hecho_por   text NOT NULL,
  creado_por  uuid NOT NULL,
  creado_en   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT orden_numero UNIQUE (tenant_id, tipo, numero),
  CONSTRAINT orden_clave UNIQUE (tenant_id, clave),
  CONSTRAINT orden_contacto FOREIGN KEY (tenant_id, contacto_id) REFERENCES inventario.contacto (tenant_id, id),
  CONSTRAINT orden_almacen FOREIGN KEY (tenant_id, almacen_id) REFERENCES inventario.almacen (tenant_id, id),
  CHECK (descuento <= subtotal)
);
CREATE INDEX orden_lista ON inventario.orden (tenant_id, tipo, id);
CREATE INDEX orden_pendiente ON inventario.orden (tenant_id, tipo, id) WHERE estado IN ('confirmada', 'parcial');
CREATE INDEX orden_por_pagar ON inventario.orden (tenant_id, tipo, contacto_id, id) WHERE saldo <> 0;
CREATE INDEX orden_de_contacto ON inventario.orden (tenant_id, contacto_id, id);
SELECT sdk.aislar('inventario.orden');

-- hecho es lo entregado o recibido, y devuelto lo que volvió de eso.
CREATE TABLE inventario.orden_linea (
  tenant_id   uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id          uuid NOT NULL DEFAULT uuidv7(),
  orden_id    uuid NOT NULL,
  posicion    integer NOT NULL,
  articulo_id uuid NOT NULL,
  descripcion text NOT NULL,
  cantidad    numeric(14,3) NOT NULL CHECK (cantidad >= 0),
  precio      numeric(14,4) NOT NULL CHECK (precio >= 0),
  hecho       numeric(14,3) NOT NULL DEFAULT 0,
  devuelto    numeric(14,3) NOT NULL DEFAULT 0,
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT orden_linea_articulo_unico UNIQUE (tenant_id, orden_id, articulo_id),
  FOREIGN KEY (tenant_id, orden_id) REFERENCES inventario.orden (tenant_id, id) ON DELETE CASCADE,
  CONSTRAINT orden_linea_articulo FOREIGN KEY (tenant_id, articulo_id) REFERENCES inventario.articulo (tenant_id, id),
  CHECK (hecho <= cantidad AND devuelto <= hecho AND devuelto >= 0)
);
CREATE INDEX orden_linea_de_articulo ON inventario.orden_linea (tenant_id, articulo_id);
SELECT sdk.aislar('inventario.orden_linea');

-- Todo cambio de existencias deja una fila. No se modifican ni se borran.
CREATE TABLE inventario.movimiento (
  tenant_id   uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id          uuid NOT NULL DEFAULT uuidv7(),
  fecha       date NOT NULL,
  tipo        text NOT NULL CHECK (tipo IN ('inicial', 'compra', 'venta', 'ajuste', 'traslado', 'devolucion_compra', 'devolucion_venta')),
  articulo_id uuid NOT NULL,
  almacen_id  uuid NOT NULL,
  cantidad    numeric(14,3) NOT NULL CHECK (cantidad <> 0),
  saldo       numeric(16,3) NOT NULL, -- del producto en ese almacén, después del movimiento
  costo       numeric(14,4) NOT NULL, -- de una unidad, en ese momento
  importe     numeric(16,2) NOT NULL DEFAULT 0, -- lo vendido o comprado, ya con descuento
  orden_id    uuid,
  linea_id    uuid,
  motivo      text NOT NULL DEFAULT '',
  nota        text NOT NULL DEFAULT '',
  hecho_por   text NOT NULL,
  creado_por  uuid NOT NULL,
  creado_en   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  FOREIGN KEY (tenant_id, articulo_id) REFERENCES inventario.articulo (tenant_id, id),
  FOREIGN KEY (tenant_id, almacen_id) REFERENCES inventario.almacen (tenant_id, id),
  FOREIGN KEY (tenant_id, orden_id) REFERENCES inventario.orden (tenant_id, id),
  FOREIGN KEY (tenant_id, linea_id) REFERENCES inventario.orden_linea (tenant_id, id)
);
CREATE INDEX movimiento_articulo ON inventario.movimiento (tenant_id, articulo_id, id);
CREATE INDEX movimiento_linea ON inventario.movimiento (tenant_id, linea_id) WHERE linea_id IS NOT NULL;
CREATE INDEX movimiento_orden ON inventario.movimiento (tenant_id, orden_id) WHERE orden_id IS NOT NULL;
CREATE INDEX movimiento_ventas ON inventario.movimiento (tenant_id, fecha) WHERE tipo IN ('venta', 'devolucion_venta');
SELECT sdk.aislar('inventario.movimiento');

-- Un turno de caja es de una persona: responde por el efectivo que recibió.
CREATE TABLE inventario.turno (
  tenant_id  uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id         uuid NOT NULL DEFAULT uuidv7(),
  inicial    numeric(16,2) NOT NULL CHECK (inicial >= 0),
  cerrado_en timestamptz,
  esperado   numeric(16,2), -- efectivo que debía haber al cerrar
  contado    numeric(16,2), -- efectivo que la persona contó
  nota       text NOT NULL DEFAULT '',
  hecho_por  text NOT NULL,
  creado_por uuid NOT NULL,
  creado_en  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  CHECK ((cerrado_en IS NULL) = (contado IS NULL) AND (cerrado_en IS NULL) = (esperado IS NULL))
);
CREATE UNIQUE INDEX turno_abierto ON inventario.turno (tenant_id, creado_por) WHERE cerrado_en IS NULL;
SELECT sdk.aislar('inventario.turno');

-- Todo el dinero que entra (positivo) o sale (negativo). No se modifica ni se
-- borra: un error se corrige con otra fila contraria.
CREATE TABLE inventario.pago (
  tenant_id  uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id         uuid NOT NULL DEFAULT uuidv7(),
  fecha      date NOT NULL,
  medio      text NOT NULL CHECK (medio IN ('efectivo', 'qr', 'transferencia', 'tarjeta', 'saldo')), -- saldo: pasa lo que estaba a favor a otra orden
  importe    numeric(16,2) NOT NULL CHECK (importe <> 0),
  orden_id   uuid, -- sin orden es un ingreso o retiro de caja
  turno_id   uuid,
  motivo     text NOT NULL DEFAULT '',
  corrige_id uuid,
  clave      uuid, -- repetir el envío no repite el pago
  hecho_por  text NOT NULL,
  creado_por uuid NOT NULL,
  creado_en  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT pago_corregido UNIQUE (tenant_id, corrige_id),
  FOREIGN KEY (tenant_id, orden_id) REFERENCES inventario.orden (tenant_id, id),
  FOREIGN KEY (tenant_id, turno_id) REFERENCES inventario.turno (tenant_id, id),
  FOREIGN KEY (tenant_id, corrige_id) REFERENCES inventario.pago (tenant_id, id),
  CHECK (orden_id IS NOT NULL OR (medio = 'efectivo' AND turno_id IS NOT NULL))
);
CREATE INDEX pago_orden ON inventario.pago (tenant_id, orden_id) WHERE orden_id IS NOT NULL;
CREATE INDEX pago_turno ON inventario.pago (tenant_id, turno_id) WHERE turno_id IS NOT NULL;
CREATE INDEX pago_clave ON inventario.pago (tenant_id, clave) WHERE clave IS NOT NULL;
CREATE INDEX pago_fecha ON inventario.pago (tenant_id, fecha);
SELECT sdk.aislar('inventario.pago');
