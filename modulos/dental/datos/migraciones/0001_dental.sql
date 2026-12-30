-- Una fila por empresa. También lleva los números de presupuestos y recibos.
CREATE TABLE dental.ajustes (
  tenant_id          uuid NOT NULL DEFAULT sdk.tenant_actual(),
  moneda             text NOT NULL DEFAULT 'Bs',
  codigo_pais        text NOT NULL DEFAULT '591',
  zona               text NOT NULL DEFAULT 'America/La_Paz',
  abre               smallint NOT NULL DEFAULT 480, -- minutos desde medianoche
  cierra             smallint NOT NULL DEFAULT 1200,
  telefono           text NOT NULL DEFAULT '',
  direccion          text NOT NULL DEFAULT '',
  especialidades     text[] NOT NULL DEFAULT '{general}',
  sillones           smallint NOT NULL DEFAULT 0 CHECK (sillones BETWEEN 0 AND 100), -- 0: la agenda no los controla
  guardado           boolean NOT NULL DEFAULT false,
  ultimo_presupuesto integer NOT NULL DEFAULT 0,
  ultimo_recibo      integer NOT NULL DEFAULT 0,
  PRIMARY KEY (tenant_id),
  CHECK (abre >= 0 AND cierra <= 1440 AND abre < cierra)
);
SELECT sdk.aislar('dental.ajustes');

CREATE TABLE dental.especialista (
  tenant_id    uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id           uuid NOT NULL DEFAULT uuidv7(),
  nombre       text NOT NULL,
  especialidad text NOT NULL,
  matricula    text NOT NULL,
  color        smallint NOT NULL CHECK (color BETWEEN 1 AND 8),
  comision     numeric(5,2) NOT NULL CHECK (comision BETWEEN 0 AND 100),
  activo       boolean NOT NULL,
  PRIMARY KEY (tenant_id, id)
);
SELECT sdk.aislar('dental.especialista');

-- atiende y deja son marcas del odontograma: una resina atiende caries y deja
-- una obturación.
CREATE TABLE dental.tratamiento (
  tenant_id uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id        uuid NOT NULL DEFAULT uuidv7(),
  nombre    text NOT NULL,
  categoria text NOT NULL,
  precio    numeric(12,2) NOT NULL CHECK (precio >= 0),
  minutos   smallint NOT NULL,
  por_pieza boolean NOT NULL,
  atiende   text NOT NULL,
  deja      text NOT NULL,
  activo    boolean NOT NULL,
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT tratamiento_nombre UNIQUE (tenant_id, nombre)
);
SELECT sdk.aislar('dental.tratamiento');

CREATE TABLE dental.paciente (
  tenant_id       uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id              uuid NOT NULL DEFAULT uuidv7(),
  nombre          text NOT NULL,
  documento       text NOT NULL,
  nacimiento      date,
  sexo            text NOT NULL,
  telefono        text NOT NULL,
  correo          text NOT NULL,
  direccion       text NOT NULL,
  responsable     text NOT NULL, -- tutor o contacto de emergencia, con su teléfono
  notas           text NOT NULL,
  proximo_control date,
  activo          boolean NOT NULL DEFAULT true,
  creado_por      uuid NOT NULL,
  creado_en       timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id)
);
CREATE UNIQUE INDEX paciente_documento ON dental.paciente (tenant_id, documento) WHERE documento <> '';
CREATE INDEX ON dental.paciente (tenant_id, proximo_control) WHERE proximo_control IS NOT NULL;
SELECT sdk.aislar('dental.paciente');

CREATE TABLE dental.antecedentes (
  tenant_id      uuid NOT NULL DEFAULT sdk.tenant_actual(),
  paciente_id    uuid NOT NULL,
  alergias       text NOT NULL,
  medicamentos   text NOT NULL,
  condiciones    text[] NOT NULL,
  observaciones  text NOT NULL,
  modificado_por uuid NOT NULL,
  modificado_en  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, paciente_id),
  FOREIGN KEY (tenant_id, paciente_id) REFERENCES dental.paciente (tenant_id, id)
);
SELECT sdk.aislar('dental.antecedentes');

-- Fecha y minutos son del reloj del consultorio, sin zona horaria.
CREATE TABLE dental.cita (
  tenant_id      uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id             uuid NOT NULL DEFAULT uuidv7(),
  paciente_id    uuid NOT NULL,
  especialista_id uuid NOT NULL,
  fecha          date NOT NULL,
  inicio         smallint NOT NULL,
  minutos        smallint NOT NULL CHECK (minutos > 0),
  motivo         text NOT NULL,
  estado         text NOT NULL DEFAULT 'programada'
    CHECK (estado IN ('programada', 'confirmada', 'en_sala', 'atendida', 'no_asistio', 'cancelada')),
  creado_por     uuid NOT NULL,
  creado_en      timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  FOREIGN KEY (tenant_id, paciente_id) REFERENCES dental.paciente (tenant_id, id),
  FOREIGN KEY (tenant_id, especialista_id) REFERENCES dental.especialista (tenant_id, id),
  CHECK (inicio >= 0 AND inicio + minutos <= 1440)
);
CREATE INDEX ON dental.cita (tenant_id, fecha);
CREATE INDEX ON dental.cita (tenant_id, paciente_id, fecha);
SELECT sdk.aislar('dental.cita');

-- Una atención. No se edita ni se borra: se anula con su motivo.
CREATE TABLE dental.evolucion (
  tenant_id        uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id               uuid NOT NULL DEFAULT uuidv7(),
  paciente_id      uuid NOT NULL,
  especialista_id   uuid NOT NULL,
  cita_id          uuid,
  fecha            date NOT NULL,
  nota             text NOT NULL,
  indicaciones     text NOT NULL,
  hecho            text[] NOT NULL, -- copia de lo realizado, para que la historia no cambie
  anulada_en       timestamptz,
  motivo_anulacion text NOT NULL DEFAULT '',
  creado_por       uuid NOT NULL,
  creado_en        timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  FOREIGN KEY (tenant_id, paciente_id) REFERENCES dental.paciente (tenant_id, id),
  FOREIGN KEY (tenant_id, especialista_id) REFERENCES dental.especialista (tenant_id, id),
  FOREIGN KEY (tenant_id, cita_id) REFERENCES dental.cita (tenant_id, id)
);
CREATE INDEX ON dental.evolucion (tenant_id, paciente_id);
CREATE UNIQUE INDEX evolucion_cita ON dental.evolucion (tenant_id, cita_id) WHERE cita_id IS NOT NULL AND anulada_en IS NULL;
SELECT sdk.aislar('dental.evolucion');

-- Marcas del odontograma. Retirar una conserva la fila, para ver el historial.
CREATE TABLE dental.hallazgo (
  tenant_id    uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id           uuid NOT NULL DEFAULT uuidv7(),
  paciente_id  uuid NOT NULL,
  pieza        smallint NOT NULL,
  cara         text NOT NULL, -- V, L, M, D, O, o vacío si es toda la pieza
  marca        text NOT NULL,
  evolucion_id uuid, -- la atención que la dejó
  retirado_por uuid, -- la atención que la resolvió, si fue una atención
  retirado_en  timestamptz,
  creado_por   uuid NOT NULL,
  creado_en    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  FOREIGN KEY (tenant_id, paciente_id) REFERENCES dental.paciente (tenant_id, id),
  FOREIGN KEY (tenant_id, evolucion_id) REFERENCES dental.evolucion (tenant_id, id),
  FOREIGN KEY (tenant_id, retirado_por) REFERENCES dental.evolucion (tenant_id, id)
);
CREATE UNIQUE INDEX hallazgo_vigente ON dental.hallazgo (tenant_id, paciente_id, pieza, cara, marca) WHERE retirado_en IS NULL;
SELECT sdk.aislar('dental.hallazgo');

-- cerrado: no se hará lo que falta. Lo ya hecho se sigue debiendo.
-- directo: lo creó una atención, con lo que se hizo fuera de un presupuesto.
-- Con cuotas se paga un inicial al aprobar y el resto en partes iguales, una por
-- mes desde primera_cuota.
CREATE TABLE dental.presupuesto (
  tenant_id      uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id             uuid NOT NULL DEFAULT uuidv7(),
  numero         integer NOT NULL,
  paciente_id    uuid NOT NULL,
  especialista_id uuid NOT NULL,
  fecha          date NOT NULL,
  estado         text NOT NULL CHECK (estado IN ('borrador', 'aprobado', 'rechazado', 'cerrado')),
  descuento      numeric(5,2) NOT NULL CHECK (descuento BETWEEN 0 AND 100),
  notas          text NOT NULL,
  directo        boolean NOT NULL DEFAULT false,
  cuotas         smallint NOT NULL DEFAULT 0 CHECK (cuotas BETWEEN 0 AND 60),
  inicial        numeric(12,2) NOT NULL DEFAULT 0 CHECK (inicial >= 0),
  primera_cuota  date,
  creado_por     uuid NOT NULL,
  creado_en      timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT presupuesto_numero UNIQUE (tenant_id, numero),
  CHECK ((cuotas > 0) = (primera_cuota IS NOT NULL)),
  FOREIGN KEY (tenant_id, paciente_id) REFERENCES dental.paciente (tenant_id, id),
  FOREIGN KEY (tenant_id, especialista_id) REFERENCES dental.especialista (tenant_id, id)
);
CREATE INDEX ON dental.presupuesto (tenant_id, paciente_id);
SELECT sdk.aislar('dental.presupuesto');

-- importe es el precio con el descuento del presupuesto ya aplicado.
CREATE TABLE dental.linea (
  tenant_id      uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id             uuid NOT NULL DEFAULT uuidv7(),
  presupuesto_id uuid NOT NULL,
  tratamiento_id uuid NOT NULL,
  orden          smallint NOT NULL,
  nombre         text NOT NULL,
  pieza          smallint, -- NULL: toda la boca
  caras          text NOT NULL,
  precio         numeric(12,2) NOT NULL CHECK (precio >= 0),
  importe        numeric(12,2) NOT NULL CHECK (importe >= 0),
  evolucion_id   uuid, -- la atención en que se hizo
  especialista_id uuid, -- quien lo hizo
  hecha_en       date,
  PRIMARY KEY (tenant_id, id),
  FOREIGN KEY (tenant_id, presupuesto_id) REFERENCES dental.presupuesto (tenant_id, id) ON DELETE CASCADE,
  FOREIGN KEY (tenant_id, tratamiento_id) REFERENCES dental.tratamiento (tenant_id, id),
  FOREIGN KEY (tenant_id, evolucion_id) REFERENCES dental.evolucion (tenant_id, id),
  FOREIGN KEY (tenant_id, especialista_id) REFERENCES dental.especialista (tenant_id, id)
);
CREATE INDEX ON dental.linea (tenant_id, presupuesto_id);
CREATE INDEX ON dental.linea (tenant_id, hecha_en) WHERE hecha_en IS NOT NULL;
SELECT sdk.aislar('dental.linea');

-- El turno de una persona que cobra. Cada una tiene una sola caja abierta.
CREATE TABLE dental.caja (
  tenant_id   uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id          uuid NOT NULL DEFAULT uuidv7(),
  usuario_id  uuid NOT NULL,
  responsable text NOT NULL,
  inicial     numeric(12,2) NOT NULL CHECK (inicial >= 0),
  abierta_en  timestamptz NOT NULL DEFAULT now(),
  cerrada_en  timestamptz,
  esperado    numeric(12,2), -- efectivo que debía haber al cerrar
  contado     numeric(12,2),
  nota        text NOT NULL DEFAULT '',
  PRIMARY KEY (tenant_id, id)
);
CREATE UNIQUE INDEX caja_abierta ON dental.caja (tenant_id, usuario_id) WHERE cerrada_en IS NULL;
SELECT sdk.aislar('dental.caja');

-- Todo el dinero que entra y sale. No se edita ni se borra: se anula.
CREATE TABLE dental.movimiento (
  tenant_id        uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id               uuid NOT NULL DEFAULT uuidv7(),
  numero           integer NOT NULL,
  tipo             text NOT NULL CHECK (tipo IN ('pago', 'devolucion', 'ingreso', 'gasto')),
  metodo           text NOT NULL CHECK (metodo IN ('efectivo', 'qr', 'transferencia', 'tarjeta')),
  monto            numeric(12,2) NOT NULL CHECK (monto > 0),
  fecha            date NOT NULL,
  paciente_id      uuid,
  caja_id          uuid,
  categoria        text NOT NULL,
  concepto         text NOT NULL,
  anulado_en       timestamptz,
  motivo_anulacion text NOT NULL DEFAULT '',
  creado_por       uuid NOT NULL,
  autor            text NOT NULL,
  creado_en        timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT movimiento_numero UNIQUE (tenant_id, numero),
  FOREIGN KEY (tenant_id, paciente_id) REFERENCES dental.paciente (tenant_id, id),
  FOREIGN KEY (tenant_id, caja_id) REFERENCES dental.caja (tenant_id, id),
  CHECK ((tipo IN ('pago', 'devolucion')) = (paciente_id IS NOT NULL)),
  CHECK (metodo <> 'efectivo' OR caja_id IS NOT NULL)
);
CREATE INDEX ON dental.movimiento (tenant_id, fecha);
CREATE INDEX ON dental.movimiento (tenant_id, paciente_id) WHERE paciente_id IS NOT NULL;
CREATE INDEX ON dental.movimiento (tenant_id, caja_id) WHERE caja_id IS NOT NULL;
SELECT sdk.aislar('dental.movimiento');

-- El id es también el del archivo guardado.
CREATE TABLE dental.archivo (
  tenant_id   uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id          uuid NOT NULL DEFAULT uuidv7(),
  paciente_id uuid NOT NULL,
  nombre      text NOT NULL,
  clase       text NOT NULL CHECK (clase IN ('radiografia', 'foto', 'documento', 'consentimiento')),
  tipo        text NOT NULL,
  tamano      bigint NOT NULL,
  pieza       smallint, -- si muestra una sola
  ejemplo     boolean NOT NULL DEFAULT false, -- la imagen de muestra viene con el programa
  creado_por  uuid NOT NULL,
  creado_en   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  FOREIGN KEY (tenant_id, paciente_id) REFERENCES dental.paciente (tenant_id, id)
);
CREATE INDEX ON dental.archivo (tenant_id, paciente_id);
SELECT sdk.aislar('dental.archivo');

-- Totales de cada presupuesto y sus cuotas. cuota es el monto de cada una; la
-- última ajusta los centavos. exigible es lo que ya corresponde pagar: con
-- cuotas, el inicial y las vencidas; sin ellas, lo realizado.
CREATE VIEW dental.plan WITH (security_invoker = true) AS
SELECT b.tenant_id, b.id AS presupuesto_id, l.subtotal, l.total, l.realizado, l.lineas, l.hechas, q.cuota, v.vencidas,
  (CASE WHEN b.estado NOT IN ('aprobado', 'cerrado') THEN 0
    WHEN b.cuotas = 0 OR b.estado = 'cerrado' THEN l.realizado
    WHEN v.vencidas = b.cuotas THEN l.total
    ELSE least(l.total, b.inicial + v.vencidas * q.cuota) END)::numeric(12,2) AS exigible
FROM dental.presupuesto b
CROSS JOIN LATERAL (
  SELECT coalesce(sum(precio), 0)::numeric(12,2) AS subtotal, coalesce(sum(importe), 0)::numeric(12,2) AS total,
    coalesce(sum(importe) FILTER (WHERE hecha_en IS NOT NULL), 0)::numeric(12,2) AS realizado,
    count(*)::int AS lineas, count(hecha_en)::int AS hechas
  FROM dental.linea WHERE tenant_id = b.tenant_id AND presupuesto_id = b.id
) l
CROSS JOIN LATERAL (SELECT coalesce(round((l.total - b.inicial) / nullif(b.cuotas, 0), 2), 0)::numeric(12,2) AS cuota) q
CROSS JOIN LATERAL (
  SELECT count(*)::int AS vencidas FROM generate_series(0, b.cuotas - 1) n
  WHERE (b.primera_cuota + make_interval(months => n))::date
    <= (now() AT TIME ZONE coalesce((SELECT zona FROM dental.ajustes a WHERE a.tenant_id = b.tenant_id), 'America/La_Paz'))::date
) v;

-- Cuenta de cada paciente. aprobado es todo lo que aceptó; realizado, lo ya
-- hecho; exigible, lo que ya corresponde pagar; pagado, sus pagos menos las
-- devoluciones. Debe exigible menos pagado.
CREATE VIEW dental.cuenta WITH (security_invoker = true) AS
SELECT p.tenant_id, p.id AS paciente_id,
  coalesce(l.aprobado, 0)::numeric(12,2) AS aprobado,
  coalesce(l.realizado, 0)::numeric(12,2) AS realizado,
  coalesce(l.exigible, 0)::numeric(12,2) AS exigible,
  coalesce(m.pagado, 0)::numeric(12,2) AS pagado
FROM dental.paciente p
LEFT JOIN LATERAL (
  SELECT sum(CASE b.estado WHEN 'aprobado' THEN n.total ELSE n.realizado END) AS aprobado,
    sum(n.realizado) AS realizado, sum(n.exigible) AS exigible
  FROM dental.presupuesto b JOIN dental.plan n ON n.tenant_id = b.tenant_id AND n.presupuesto_id = b.id
  WHERE b.tenant_id = p.tenant_id AND b.paciente_id = p.id AND b.estado IN ('aprobado', 'cerrado')
) l ON true
LEFT JOIN LATERAL (
  SELECT sum(CASE m.tipo WHEN 'pago' THEN m.monto ELSE -m.monto END) AS pagado
  FROM dental.movimiento m
  WHERE m.tenant_id = p.tenant_id AND m.paciente_id = p.id AND m.anulado_en IS NULL
) m ON true;
