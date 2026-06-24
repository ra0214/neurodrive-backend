-- ============================================================
--  NeuroDrive — Script de creación de base de datos
--  PostgreSQL 14+
--  Ejecutar en orden: las FK dependen de tablas anteriores
-- ============================================================

-- Crear la base de datos (ejecutar con superusuario si no existe)
-- CREATE DATABASE neurodrive;
-- \c neurodrive

-- ============================================================
-- 1. EMPRESAS
--    Dueños de flotillas de transporte (login B2B)
-- ============================================================
CREATE TABLE IF NOT EXISTS empresas (
    id             SERIAL PRIMARY KEY,
    nombre_empresa VARCHAR(200) NOT NULL,
    rfc            VARCHAR(13)  UNIQUE NOT NULL,
    telefono       VARCHAR(20),
    correo         VARCHAR(150) UNIQUE NOT NULL,
    password_hash  VARCHAR(255) NOT NULL
);

-- ============================================================
-- 2. VEHICULOS
--    Unidades de la flotilla, vinculadas a una empresa
-- ============================================================
CREATE TABLE IF NOT EXISTS vehiculos (
    id               SERIAL PRIMARY KEY,
    id_empresa       INT          NOT NULL REFERENCES empresas(id) ON DELETE CASCADE,
    placas           VARCHAR(20)  UNIQUE NOT NULL,
    numero_economico VARCHAR(50),
    modelo           VARCHAR(100),
    marca            VARCHAR(100)
);

-- ============================================================
-- 3. DISPOSITIVOS
--    Tarjetas ESP32 instaladas en cada vehículo (hardware IoT)
-- ============================================================
CREATE TABLE IF NOT EXISTS dispositivos (
    id               SERIAL PRIMARY KEY,
    id_vehiculo      INT          NOT NULL REFERENCES vehiculos(id) ON DELETE CASCADE,
    numero_serie_mac VARCHAR(50)  UNIQUE NOT NULL,
    token_auth_mqtt  VARCHAR(255),
    estatus          VARCHAR(30)  NOT NULL DEFAULT 'activo'
        CHECK (estatus IN ('activo', 'inactivo', 'en_mantenimiento'))
);

-- ============================================================
-- 4. CHOFERES
--    Conductores registrados por empresa
-- ============================================================
CREATE TABLE IF NOT EXISTS choferes (
    id              SERIAL PRIMARY KEY,
    id_empresa      INT         NOT NULL REFERENCES empresas(id) ON DELETE CASCADE,
    nombre          VARCHAR(100) NOT NULL,
    apellidos       VARCHAR(100) NOT NULL,
    numero_licencia VARCHAR(50)  UNIQUE NOT NULL,
    telefono        VARCHAR(20),
    estatus         VARCHAR(30)  NOT NULL DEFAULT 'activo'
        CHECK (estatus IN ('activo', 'inactivo', 'suspendido'))
);

-- ============================================================
-- 5. ASIGNACIONES DE TURNO
--    Tabla asociativa que vincula chofer <-> vehículo por turno
--    Resuelve el cambio diario de unidad según turno laboral
-- ============================================================
CREATE TABLE IF NOT EXISTS asignaciones_turno (
    id               SERIAL PRIMARY KEY,
    id_chofer        INT         NOT NULL REFERENCES choferes(id)  ON DELETE CASCADE,
    id_vehiculo      INT         NOT NULL REFERENCES vehiculos(id) ON DELETE CASCADE,
    fecha_asignacion DATE        NOT NULL,
    hora_entrada     VARCHAR(5)  NOT NULL,   -- Formato "HH:MM"
    hora_salida      VARCHAR(5)  NOT NULL    -- Formato "HH:MM"
);

CREATE INDEX IF NOT EXISTS idx_asignaciones_chofer   ON asignaciones_turno(id_chofer);
CREATE INDEX IF NOT EXISTS idx_asignaciones_vehiculo ON asignaciones_turno(id_vehiculo);
CREATE INDEX IF NOT EXISTS idx_asignaciones_fecha    ON asignaciones_turno(fecha_asignacion);

-- ============================================================
-- 6. LOG DE ALERTAS
--    Telemetría MQTT del ESP32: nivel de fatiga por parpadeo
--    Tabla clave para el módulo de minería de datos K-Means
-- ============================================================
CREATE TABLE IF NOT EXISTS log_alertas (
    id                   SERIAL PRIMARY KEY,
    id_dispositivo       INT         NOT NULL REFERENCES dispositivos(id) ON DELETE CASCADE,
    id_chofer            INT         NOT NULL REFERENCES choferes(id)     ON DELETE CASCADE,
    fecha_hora           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    nivel_fatiga         VARCHAR(10) NOT NULL
        CHECK (nivel_fatiga IN ('Verde', 'Amarillo', 'Rojo')),
    duracion_parpadeo_ms INT         NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_log_alertas_chofer      ON log_alertas(id_chofer);
CREATE INDEX IF NOT EXISTS idx_log_alertas_dispositivo ON log_alertas(id_dispositivo);
CREATE INDEX IF NOT EXISTS idx_log_alertas_nivel       ON log_alertas(nivel_fatiga);
CREATE INDEX IF NOT EXISTS idx_log_alertas_fecha       ON log_alertas(fecha_hora DESC);

-- ============================================================
-- 7. FAMILIARES
--    Contactos de emergencia del chofer
--    Reciben alertas push automáticas vía Firebase Cloud Messaging
-- ============================================================
CREATE TABLE IF NOT EXISTS familiares (
    id                  SERIAL PRIMARY KEY,
    id_chofer           INT          NOT NULL REFERENCES choferes(id) ON DELETE CASCADE,
    nombre              VARCHAR(150) NOT NULL,
    telefono_emergencia VARCHAR(20)  NOT NULL,
    token_firebase_push TEXT         -- Token FCM del dispositivo móvil del familiar
);

-- ============================================================
-- 8. FEEDBACK
--    Reseñas comunitarias del sistema NeuroDrive (1-5 estrellas)
-- ============================================================
CREATE TABLE IF NOT EXISTS feedback (
    id                    SERIAL PRIMARY KEY,
    id_chofer             INT      NOT NULL REFERENCES choferes(id) ON DELETE CASCADE,
    calificacion_estrellas SMALLINT NOT NULL
        CHECK (calificacion_estrellas BETWEEN 1 AND 5),
    comentario            TEXT,
    fecha                 DATE     NOT NULL DEFAULT CURRENT_DATE
);

-- ============================================================
-- VERIFICACIÓN: muestra las tablas creadas
-- ============================================================
SELECT table_name
FROM information_schema.tables
WHERE table_schema = 'public'
ORDER BY table_name;
