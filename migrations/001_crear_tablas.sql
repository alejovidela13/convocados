-- Convocados: borrador fisico para MySQL 8.0.42; ejecutar como administrador.
USE convocados;

CREATE TABLE `jugadores` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `usuario_id` BIGINT UNSIGNED NULL,
  `localidad_id` BIGINT UNSIGNED NULL,
  `nombre_completo` VARCHAR(150) NULL,
  `telefono_normalizado` VARCHAR(16) NULL,
  `fecha_nacimiento` DATE NULL,
  `estado_identidad` VARCHAR(32) NOT NULL,
  `mayoria_edad_declarada` BOOLEAN NOT NULL,
  `telefono_verificado_en` DATETIME(6) NULL,
  `creado_en` DATETIME(6) NOT NULL,
  `anonimizado_en` DATETIME(6) NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `usuarios` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `email` VARCHAR(254) NULL,
  `estado` VARCHAR(32) NOT NULL,
  `registrado_en` DATETIME(6) NOT NULL,
  `email_verificado_en` DATETIME(6) NULL,
  `desactivado_en` DATETIME(6) NULL,
  `ultimo_acceso_en` DATETIME(6) NULL,
  `anonimizado_en` DATETIME(6) NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `metodos_autenticacion` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `usuario_id` BIGINT UNSIGNED NOT NULL,
  `tipo` VARCHAR(32) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `hash_contrasena` VARCHAR(255) NULL,
  `identificador_proveedor` VARCHAR(255) NULL,
  `proveedor` VARCHAR(50) NULL,
  `vinculado_en` DATETIME(6) NOT NULL,
  `ultimo_uso_en` DATETIME(6) NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `sesiones` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `usuario_id` BIGINT UNSIGNED NOT NULL,
  `hash_token` BINARY(32) NOT NULL,
  `alcance` VARCHAR(32) NOT NULL,
  `creado_en` DATETIME(6) NOT NULL,
  `vence_en` DATETIME(6) NOT NULL,
  `ultima_actividad_en` DATETIME(6) NULL,
  `estado` VARCHAR(32) NOT NULL,
  `revocado_en` DATETIME(6) NULL,
  `motivo_revocacion` TEXT NULL,
  `ultima_reautenticacion_en` DATETIME(6) NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `tokens_seguridad` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `usuario_id` BIGINT UNSIGNED NULL,
  `jugador_id` BIGINT UNSIGNED NULL,
  `partido_id` BIGINT UNSIGNED NULL,
  `hash_token` BINARY(32) NOT NULL,
  `finalidad` VARCHAR(50) NOT NULL,
  `emitido_en` DATETIME(6) NOT NULL,
  `vence_en` DATETIME(6) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `usado_en` DATETIME(6) NULL,
  `revocado_en` DATETIME(6) NULL,
  `email_pendiente` VARCHAR(254) NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `solicitudes_eliminacion` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `usuario_id` BIGINT UNSIGNED NOT NULL,
  `solicitado_en` DATETIME(6) NOT NULL,
  `limite_en` DATETIME(6) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `estado_anterior` VARCHAR(32) NULL,
  `desistido_en` DATETIME(6) NULL,
  `ejecutado_en` DATETIME(6) NULL,
  `conservacion_excepcional` TEXT NULL,
  `usuario_pendiente_id` BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN estado = 'pendiente' THEN usuario_id ELSE NULL END) STORED,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `acreditaciones_identidad` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `usuario_id` BIGINT UNSIGNED NOT NULL,
  `jugador_id` BIGINT UNSIGNED NOT NULL,
  `finalidad` VARCHAR(50) NOT NULL,
  `iniciado_en` DATETIME(6) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `metodo` VARCHAR(50) NULL,
  `resuelto_en` DATETIME(6) NULL,
  `resultado` VARCHAR(32) NULL,
  `evidencia_minima` JSON NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `partidos` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `organizador_id` BIGINT UNSIGNED NOT NULL,
  `cancha_id` BIGINT UNSIGNED NOT NULL,
  `modalidad_id` BIGINT UNSIGNED NOT NULL,
  `inicio` DATETIME(6) NOT NULL,
  `fin` DATETIME(6) NOT NULL,
  `tipo_convocatoria` VARCHAR(32) NOT NULL,
  `codigo_publico` VARCHAR(64) NOT NULL,
  `version` INT UNSIGNED NOT NULL DEFAULT 1,
  `creado_en` DATETIME(6) NOT NULL,
  `cancelado_en` DATETIME(6) NULL,
  `motivo_cancelacion` TEXT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `solicitudes_participacion` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `partido_id` BIGINT UNSIGNED NOT NULL,
  `solicitante_id` BIGINT UNSIGNED NOT NULL,
  `equipo_permanente_id` BIGINT UNSIGNED NULL,
  `tipo` VARCHAR(32) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `huella_integrantes` BINARY(32) NULL,
  `solicitado_en` DATETIME(6) NOT NULL,
  `resuelto_en` DATETIME(6) NULL,
  `motivo` TEXT NULL,
  `retirado_en` DATETIME(6) NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `integrantes_solicitud` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `solicitud_id` BIGINT UNSIGNED NOT NULL,
  `jugador_id` BIGINT UNSIGNED NOT NULL,
  `integrante_equipo_id` BIGINT UNSIGNED NULL,
  `incorporado_en` DATETIME(6) NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `participaciones` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `partido_id` BIGINT UNSIGNED NOT NULL,
  `jugador_id` BIGINT UNSIGNED NOT NULL,
  `equipo_partido_id` BIGINT UNSIGNED NULL,
  `origen` VARCHAR(32) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `incorporado_en` DATETIME(6) NOT NULL,
  `confirmado_en` DATETIME(6) NULL,
  `ultima_baja_en` DATETIME(6) NULL,
  `mayoria_edad_declarada` BOOLEAN NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `historial_participaciones` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `participacion_id` BIGINT UNSIGNED NOT NULL,
  `solicitud_id` BIGINT UNSIGNED NULL,
  `actor_usuario_id` BIGINT UNSIGNED NULL,
  `evento` VARCHAR(50) NOT NULL,
  `estado_anterior` VARCHAR(32) NULL,
  `estado_nuevo` VARCHAR(32) NULL,
  `fecha_evento` DATETIME(6) NOT NULL,
  `motivo` TEXT NULL,
  `observaciones` TEXT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `equipos_partido` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `partido_id` BIGINT UNSIGNED NOT NULL,
  `lado` TINYINT UNSIGNED NOT NULL,
  `denominacion` VARCHAR(100) NOT NULL,
  `nombre_personalizado` VARCHAR(100) NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `modificaciones_partido` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `partido_id` BIGINT UNSIGNED NOT NULL,
  `actor_usuario_id` BIGINT UNSIGNED NOT NULL,
  `fecha_evento` DATETIME(6) NOT NULL,
  `version` INT UNSIGNED NOT NULL,
  `valores_anteriores` JSON NOT NULL,
  `valores_nuevos` JSON NOT NULL,
  `motivo` TEXT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `reconfirmaciones` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `modificacion_id` BIGINT UNSIGNED NOT NULL,
  `participacion_id` BIGINT UNSIGNED NOT NULL,
  `actor_usuario_id` BIGINT UNSIGNED NULL,
  `partido_id` BIGINT UNSIGNED NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `generado_en` DATETIME(6) NOT NULL,
  `respondido_en` DATETIME(6) NULL,
  `origen_confirmacion` VARCHAR(32) NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `equipos_permanentes` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `creador_id` BIGINT UNSIGNED NOT NULL,
  `modalidad_id` BIGINT UNSIGNED NOT NULL,
  `nombre` VARCHAR(100) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `creado_en` DATETIME(6) NOT NULL,
  `modificado_en` DATETIME(6) NULL,
  `eliminado_en` DATETIME(6) NULL,
  `creador_vigente_id` BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN eliminado_en IS NULL THEN creador_id ELSE NULL END) STORED,
  `nombre_normalizado_vigente` VARCHAR(100) GENERATED ALWAYS AS (CASE WHEN eliminado_en IS NULL THEN LOWER(TRIM(nombre)) ELSE NULL END) STORED,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `integrantes_equipo` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `equipo_id` BIGINT UNSIGNED NOT NULL,
  `jugador_id` BIGINT UNSIGNED NOT NULL,
  `invitacion_id` BIGINT UNSIGNED NULL,
  `condicion` VARCHAR(32) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `incorporado_en` DATETIME(6) NOT NULL,
  `desvinculado_en` DATETIME(6) NULL,
  `motivo` TEXT NULL,
  `equipo_activo_id` BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN estado = 'activo' THEN equipo_id ELSE NULL END) STORED,
  `jugador_activo_id` BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN estado = 'activo' THEN jugador_id ELSE NULL END) STORED,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `invitaciones_equipo` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `equipo_id` BIGINT UNSIGNED NOT NULL,
  `hash_token` BINARY(32) NOT NULL,
  `emitido_en` DATETIME(6) NOT NULL,
  `vence_en` DATETIME(6) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `aceptado_en` DATETIME(6) NULL,
  `rechazado_en` DATETIME(6) NULL,
  `revocado_en` DATETIME(6) NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `consentimientos` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `integrante_equipo_id` BIGINT UNSIGNED NOT NULL,
  `finalidad` VARCHAR(50) NOT NULL,
  `otorgado_en` DATETIME(6) NOT NULL,
  `version_texto` VARCHAR(32) NOT NULL,
  `retirado_en` DATETIME(6) NULL,
  `evidencia_minima` JSON NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `registros_asistencia` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `participacion_id` BIGINT UNSIGNED NOT NULL,
  `consolidacion_id` BIGINT UNSIGNED NULL,
  `actor_usuario_id` BIGINT UNSIGNED NULL,
  `partido_id` BIGINT UNSIGNED NOT NULL,
  `situacion` VARCHAR(32) NOT NULL,
  `registrado_en` DATETIME(6) NOT NULL,
  `puntaje` TINYINT UNSIGNED GENERATED ALWAYS AS (CASE situacion WHEN 'presente' THEN 5 WHEN 'baja_tardia' THEN 3 WHEN 'ausente' THEN 1 ELSE NULL END) STORED,
  `corregido_en` DATETIME(6) NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `calificaciones` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `participacion_emisor_id` BIGINT UNSIGNED NOT NULL,
  `participacion_receptor_id` BIGINT UNSIGNED NOT NULL,
  `consolidacion_id` BIGINT UNSIGNED NULL,
  `partido_id` BIGINT UNSIGNED NOT NULL,
  `puntualidad` TINYINT UNSIGNED NOT NULL,
  `juego_limpio` TINYINT UNSIGNED NOT NULL,
  `actitud` TINYINT UNSIGNED NOT NULL,
  `nivel` TINYINT UNSIGNED NOT NULL,
  `emitido_en` DATETIME(6) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `editado_en` DATETIME(6) NULL,
  `invalidado_en` DATETIME(6) NULL,
  `rehabilitado_en` DATETIME(6) NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `consolidaciones_partido` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `partido_id` BIGINT UNSIGNED NOT NULL,
  `limite_en` DATETIME(6) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `intentos` INT UNSIGNED NOT NULL DEFAULT 0,
  `exito_en` DATETIME(6) NULL,
  `ultimo_intento_en` DATETIME(6) NULL,
  `error` TEXT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `localidades` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `nombre` VARCHAR(100) NOT NULL,
  `departamento` VARCHAR(100) NOT NULL,
  `provincia` VARCHAR(100) NOT NULL,
  `pais` CHAR(2) NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `establecimientos` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `localidad_id` BIGINT UNSIGNED NOT NULL,
  `nombre` VARCHAR(150) NOT NULL,
  `direccion` VARCHAR(255) NOT NULL,
  `latitud` DECIMAL(9,6) NOT NULL,
  `longitud` DECIMAL(10,6) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `adherido` BOOLEAN NOT NULL DEFAULT FALSE,
  `telefono` VARCHAR(16) NULL,
  `horizonte_reservas_dias` INT UNSIGNED NULL DEFAULT 30,
  `adherido_en` DATETIME(6) NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `canchas` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `establecimiento_id` BIGINT UNSIGNED NOT NULL,
  `superficie_id` BIGINT UNSIGNED NOT NULL,
  `denominacion` VARCHAR(100) NOT NULL,
  `tipo_acceso` VARCHAR(32) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `tarifa_hora` DECIMAL(12,2) NULL,
  `duracion_minima_min` INT UNSIGNED NULL,
  `intervalo_min` INT UNSIGNED NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `modalidades` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `denominacion` VARCHAR(50) NOT NULL,
  `jugadores_por_equipo` TINYINT UNSIGNED NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `superficies` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `denominacion` VARCHAR(50) NOT NULL,
  `descripcion` TEXT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `modalidades_cancha` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `cancha_id` BIGINT UNSIGNED NOT NULL,
  `modalidad_id` BIGINT UNSIGNED NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `incompatibilidades_cancha` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `cancha_a_id` BIGINT UNSIGNED NOT NULL,
  `cancha_b_id` BIGINT UNSIGNED NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `configurado_en` DATETIME(6) NOT NULL,
  `motivo` TEXT NULL,
  `desactivado_en` DATETIME(6) NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `horarios_funcionamiento` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `cancha_id` BIGINT UNSIGNED NOT NULL,
  `dia_semana` TINYINT UNSIGNED NOT NULL,
  `hora_apertura` TIME NOT NULL,
  `hora_cierre` TIME NOT NULL,
  `desplazamiento_dia_cierre` TINYINT UNSIGNED NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `importaciones_catalogo` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `gestor_id` BIGINT UNSIGNED NOT NULL,
  `nombre_archivo` VARCHAR(255) NOT NULL,
  `creado_en` DATETIME(6) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `confirmado_en` DATETIME(6) NULL,
  `resumen` JSON NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `registros_importacion` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `importacion_id` BIGINT UNSIGNED NOT NULL,
  `establecimiento_id` BIGINT UNSIGNED NULL,
  `cancha_id` BIGINT UNSIGNED NULL,
  `posicion` INT UNSIGNED NOT NULL,
  `clasificacion` VARCHAR(32) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `error` TEXT NULL,
  `coincidencia` JSON NULL,
  `resolucion` TEXT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `reservas` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `cancha_id` BIGINT UNSIGNED NOT NULL,
  `titular_usuario_id` BIGINT UNSIGNED NULL,
  `serie_id` BIGINT UNSIGNED NULL,
  `origen` VARCHAR(32) NOT NULL,
  `inicio` DATETIME(6) NOT NULL,
  `fin` DATETIME(6) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `creado_en` DATETIME(6) NOT NULL,
  `tarifa_hora_aplicada` DECIMAL(12,2) NOT NULL,
  `importe_total` DECIMAL(12,2) NOT NULL,
  `responsable_manual` VARCHAR(150) NULL,
  `telefono_manual` VARCHAR(16) NULL,
  `observaciones` TEXT NULL,
  `confirmado_en` DATETIME(6) NULL,
  `cancelado_en` DATETIME(6) NULL,
  `motivo` TEXT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `historial_reservas` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `reserva_id` BIGINT UNSIGNED NOT NULL,
  `actor_usuario_id` BIGINT UNSIGNED NULL,
  `evento` VARCHAR(50) NOT NULL,
  `fecha_evento` DATETIME(6) NOT NULL,
  `estado_anterior` VARCHAR(32) NULL,
  `estado_nuevo` VARCHAR(32) NULL,
  `importe_anterior` DECIMAL(12,2) NULL,
  `importe_nuevo` DECIMAL(12,2) NULL,
  `motivo` TEXT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `reservas_externas` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `partido_id` BIGINT UNSIGNED NOT NULL,
  `cancha_id` BIGINT UNSIGNED NOT NULL,
  `declarado_en` DATETIME(6) NOT NULL,
  `inicio_declarado` DATETIME(6) NOT NULL,
  `fin_declarado` DATETIME(6) NOT NULL,
  `vigente` BOOLEAN NOT NULL,
  `invalidado_en` DATETIME(6) NULL,
  `observaciones` TEXT NULL,
  `partido_vigente_id` BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN vigente = TRUE THEN partido_id ELSE NULL END) STORED,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `series_turnos_fijos` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `cancha_id` BIGINT UNSIGNED NOT NULL,
  `dia_semana` TINYINT UNSIGNED NOT NULL,
  `hora_inicio` TIME NOT NULL,
  `hora_fin` TIME NOT NULL,
  `desplazamiento_dia_fin` TINYINT UNSIGNED NOT NULL,
  `fecha_inicial` DATE NOT NULL,
  `fecha_final` DATE NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `finalizado_anticipadamente_en` DATETIME(6) NULL,
  `motivo` TEXT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `contactos_turno_fijo` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `serie_id` BIGINT UNSIGNED NOT NULL,
  `telefono_normalizado` VARCHAR(16) NULL,
  `posicion` TINYINT UNSIGNED NOT NULL,
  `nombre` VARCHAR(150) NOT NULL,
  `vigente_desde` DATETIME(6) NOT NULL,
  `vigente_hasta` DATETIME(6) NOT NULL,
  `serie_vigente_id` BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN vigente_hasta IS NULL THEN serie_id ELSE NULL END) STORED,
  `posicion_vigente` TINYINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN vigente_hasta IS NULL THEN posicion ELSE NULL END) STORED,
  `telefono_vigente` VARCHAR(16) GENERATED ALWAYS AS (CASE WHEN vigente_hasta IS NULL THEN telefono_normalizado ELSE NULL END) STORED,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `bloqueos_disponibilidad` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `cancha_id` BIGINT UNSIGNED NOT NULL,
  `actor_usuario_id` BIGINT UNSIGNED NOT NULL,
  `inicio` DATETIME(6) NOT NULL,
  `fin` DATETIME(6) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `creado_en` DATETIME(6) NOT NULL,
  `motivo` TEXT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `recordatorios` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `reserva_id` BIGINT UNSIGNED NULL,
  `serie_id` BIGINT UNSIGNED NULL,
  `contacto_id` BIGINT UNSIGNED NOT NULL,
  `recordatorio_sustituido_id` BIGINT UNSIGNED NULL,
  `evento_reserva_id` BIGINT UNSIGNED NULL,
  `tipo` VARCHAR(32) NOT NULL,
  `previsto_en` DATETIME(6) NOT NULL,
  `vence_en` DATETIME(6) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `marcado_enviado_en` DATETIME(6) NULL,
  `mensaje` TEXT NOT NULL,
  `clave_idempotencia` BINARY(32) NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `historial_recordatorios` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `recordatorio_id` BIGINT UNSIGNED NOT NULL,
  `actor_usuario_id` BIGINT UNSIGNED NULL,
  `evento` VARCHAR(50) NOT NULL,
  `fecha_evento` DATETIME(6) NOT NULL,
  `estado_anterior` VARCHAR(32) NULL,
  `estado_nuevo` VARCHAR(32) NULL,
  `motivo` TEXT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `vinculaciones_partido_reserva` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `partido_id` BIGINT UNSIGNED NOT NULL,
  `reserva_id` BIGINT UNSIGNED NOT NULL,
  `vinculado_en` DATETIME(6) NOT NULL,
  `desvinculado_en` DATETIME(6) NULL,
  `motivo_desvinculacion` TEXT NULL,
  `partido_vigente_id` BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN desvinculado_en IS NULL THEN partido_id ELSE NULL END) STORED,
  `reserva_vigente_id` BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN desvinculado_en IS NULL THEN reserva_id ELSE NULL END) STORED,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `roles` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `codigo` VARCHAR(50) NOT NULL,
  `nombre` VARCHAR(100) NOT NULL,
  `descripcion` TEXT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `asignaciones_rol` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `usuario_id` BIGINT UNSIGNED NOT NULL,
  `rol_id` BIGINT UNSIGNED NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `asignado_en` DATETIME(6) NOT NULL,
  `revocado_en` DATETIME(6) NULL,
  `motivo` TEXT NULL,
  `usuario_activo_id` BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN estado = 'activa' THEN usuario_id ELSE NULL END) STORED,
  `rol_activo_id` BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN estado = 'activa' THEN rol_id ELSE NULL END) STORED,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `asignaciones_administrativas` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `usuario_id` BIGINT UNSIGNED NOT NULL,
  `establecimiento_id` BIGINT UNSIGNED NOT NULL,
  `gestor_otorgante_id` BIGINT UNSIGNED NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `creado_en` DATETIME(6) NOT NULL,
  `aceptado_en` DATETIME(6) NULL,
  `activado_en` DATETIME(6) NULL,
  `revocado_en` DATETIME(6) NULL,
  `motivo` TEXT NULL,
  `usuario_activo_id` BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN estado = 'activa' THEN usuario_id ELSE NULL END) STORED,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `invitaciones_administrativas` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `asignacion_id` BIGINT UNSIGNED NOT NULL,
  `hash_token` BINARY(32) NOT NULL,
  `emitido_en` DATETIME(6) NOT NULL,
  `vence_en` DATETIME(6) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `respondido_en` DATETIME(6) NULL,
  `revocado_en` DATETIME(6) NULL,
  `asignacion_vigente_id` BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN estado = 'pendiente' THEN asignacion_id ELSE NULL END) STORED,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `credenciales_temporales` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `asignacion_id` BIGINT UNSIGNED NOT NULL,
  `hash_contrasena` VARCHAR(255) NULL,
  `emitido_en` DATETIME(6) NOT NULL,
  `vence_en` DATETIME(6) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `usado_en` DATETIME(6) NULL,
  `invalidado_en` DATETIME(6) NULL,
  `asignacion_vigente_id` BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN estado = 'pendiente' THEN asignacion_id ELSE NULL END) STORED,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `configuraciones_totp` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `usuario_id` BIGINT UNSIGNED NOT NULL,
  `secreto_cifrado` VARBINARY(512) NULL,
  `estado` VARCHAR(32) NOT NULL,
  `configurado_en` DATETIME(6) NOT NULL,
  `activado_en` DATETIME(6) NULL,
  `desactivado_en` DATETIME(6) NULL,
  `usuario_activo_id` BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN estado = 'activa' THEN usuario_id ELSE NULL END) STORED,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `codigos_recuperacion` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `configuracion_totp_id` BIGINT UNSIGNED NOT NULL,
  `hash_codigo` VARCHAR(255) NOT NULL,
  `emitido_en` DATETIME(6) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `usado_en` DATETIME(6) NULL,
  `invalidado_en` DATETIME(6) NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `registros_auditoria` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `actor_usuario_id` BIGINT UNSIGNED NULL,
  `tipo_actor` VARCHAR(32) NOT NULL,
  `fecha_evento` DATETIME(6) NOT NULL,
  `accion` VARCHAR(50) NOT NULL,
  `tipo_recurso` VARCHAR(50) NULL,
  `recurso_id` BIGINT UNSIGNED NULL,
  `resultado` VARCHAR(32) NULL,
  `motivo` TEXT NULL,
  `cambio_minimo` JSON NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `notificaciones` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `usuario_id` BIGINT UNSIGNED NULL,
  `jugador_id` BIGINT UNSIGNED NULL,
  `partido_id` BIGINT UNSIGNED NULL,
  `tipo` VARCHAR(50) NOT NULL,
  `titulo` VARCHAR(150) NOT NULL,
  `contenido` TEXT NOT NULL,
  `creado_en` DATETIME(6) NOT NULL,
  `leido_en` DATETIME(6) NULL,
  `tipo_recurso` VARCHAR(50) NULL,
  `recurso_id` BIGINT UNSIGNED NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `envios_notificacion` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `notificacion_id` BIGINT UNSIGNED NULL,
  `token_seguridad_id` BIGINT UNSIGNED NULL,
  `asignacion_administrativa_id` BIGINT UNSIGNED NULL,
  `usuario_id` BIGINT UNSIGNED NULL,
  `canal` VARCHAR(32) NOT NULL,
  `finalidad` VARCHAR(50) NOT NULL,
  `estado` VARCHAR(32) NOT NULL,
  `creado_en` DATETIME(6) NOT NULL,
  `intentos` INT UNSIGNED NOT NULL DEFAULT 0,
  `enviado_en` DATETIME(6) NULL,
  `identificador_externo` VARCHAR(255) NULL,
  `error` TEXT NULL,
  `destinatario_protegido` VARBINARY(1024) NULL,
  `clave_idempotencia` BINARY(32) NOT NULL,
  `proximo_intento_en` DATETIME(6) NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
