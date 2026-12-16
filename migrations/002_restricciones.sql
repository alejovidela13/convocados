-- Convocados: borrador fisico para MySQL 8.0.42; ejecutar como administrador.
USE convocados;

ALTER TABLE `jugadores` ADD CONSTRAINT uq_1 UNIQUE (`usuario_id`);

ALTER TABLE `jugadores` ADD CONSTRAINT uq_2 UNIQUE (`telefono_normalizado`);

ALTER TABLE `usuarios` ADD CONSTRAINT uq_3 UNIQUE (`email`);

ALTER TABLE `metodos_autenticacion` ADD CONSTRAINT uq_4 UNIQUE (`proveedor`, `identificador_proveedor`);

ALTER TABLE `sesiones` ADD CONSTRAINT uq_5 UNIQUE (`hash_token`);

ALTER TABLE `tokens_seguridad` ADD CONSTRAINT uq_6 UNIQUE (`hash_token`);

ALTER TABLE `solicitudes_eliminacion` ADD CONSTRAINT uq_7 UNIQUE (`usuario_pendiente_id`);

ALTER TABLE `partidos` ADD CONSTRAINT uq_8 UNIQUE (`codigo_publico`);

ALTER TABLE `partidos` ADD CONSTRAINT ck_9 CHECK (fin > inicio);

ALTER TABLE `integrantes_solicitud` ADD CONSTRAINT uq_10 UNIQUE (`solicitud_id`, `jugador_id`);

ALTER TABLE `participaciones` ADD CONSTRAINT uq_11 UNIQUE (`partido_id`, `jugador_id`);

ALTER TABLE `participaciones` ADD CONSTRAINT uq_12 UNIQUE (`id`, `partido_id`);

ALTER TABLE `equipos_partido` ADD CONSTRAINT uq_14 UNIQUE (`partido_id`, `lado`);

ALTER TABLE `equipos_partido` ADD CONSTRAINT uq_15 UNIQUE (`id`, `partido_id`);

ALTER TABLE `equipos_partido` ADD CONSTRAINT ck_16 CHECK (lado IN (1,2));

ALTER TABLE `modificaciones_partido` ADD CONSTRAINT uq_17 UNIQUE (`partido_id`, `version`);

ALTER TABLE `modificaciones_partido` ADD CONSTRAINT uq_18 UNIQUE (`id`, `partido_id`);

ALTER TABLE `reconfirmaciones` ADD CONSTRAINT uq_19 UNIQUE (`modificacion_id`, `participacion_id`);

ALTER TABLE `equipos_permanentes` ADD CONSTRAINT uq_22 UNIQUE (`creador_vigente_id`, `nombre_normalizado_vigente`);

ALTER TABLE `integrantes_equipo` ADD CONSTRAINT uq_23 UNIQUE (`invitacion_id`);

ALTER TABLE `integrantes_equipo` ADD CONSTRAINT uq_24 UNIQUE (`equipo_activo_id`, `jugador_activo_id`);

ALTER TABLE `invitaciones_equipo` ADD CONSTRAINT uq_25 UNIQUE (`hash_token`);

ALTER TABLE `consentimientos` ADD CONSTRAINT uq_26 UNIQUE (`integrante_equipo_id`);

ALTER TABLE `registros_asistencia` ADD CONSTRAINT uq_27 UNIQUE (`participacion_id`);

ALTER TABLE `calificaciones` ADD CONSTRAINT uq_30 UNIQUE (`participacion_emisor_id`, `participacion_receptor_id`);

ALTER TABLE `calificaciones` ADD CONSTRAINT ck_34 CHECK (puntualidad BETWEEN 1 AND 5 AND juego_limpio BETWEEN 1 AND 5 AND actitud BETWEEN 1 AND 5 AND nivel BETWEEN 1 AND 5);

ALTER TABLE `calificaciones` ADD CONSTRAINT ck_35 CHECK (participacion_emisor_id <> participacion_receptor_id);

ALTER TABLE `consolidaciones_partido` ADD CONSTRAINT uq_36 UNIQUE (`partido_id`);

ALTER TABLE `consolidaciones_partido` ADD CONSTRAINT uq_37 UNIQUE (`id`, `partido_id`);

ALTER TABLE `localidades` ADD CONSTRAINT uq_38 UNIQUE (`pais`, `provincia`, `departamento`, `nombre`);

ALTER TABLE `establecimientos` ADD CONSTRAINT ck_39 CHECK (latitud BETWEEN -90 AND 90 AND longitud BETWEEN -180 AND 180);

ALTER TABLE `canchas` ADD CONSTRAINT ck_40 CHECK (tarifa_hora >= 0 AND duracion_minima_min > 0 AND intervalo_min > 0);

ALTER TABLE `modalidades` ADD CONSTRAINT uq_41 UNIQUE (`jugadores_por_equipo`);

ALTER TABLE `superficies` ADD CONSTRAINT uq_42 UNIQUE (`denominacion`);

ALTER TABLE `modalidades_cancha` ADD CONSTRAINT uq_43 UNIQUE (`cancha_id`, `modalidad_id`);

ALTER TABLE `incompatibilidades_cancha` ADD CONSTRAINT uq_44 UNIQUE (`cancha_a_id`, `cancha_b_id`);

ALTER TABLE `incompatibilidades_cancha` ADD CONSTRAINT ck_45 CHECK (cancha_a_id < cancha_b_id);

ALTER TABLE `horarios_funcionamiento` ADD CONSTRAINT ck_46 CHECK (desplazamiento_dia_cierre IN (0,1));

ALTER TABLE `reservas` ADD CONSTRAINT uq_47 UNIQUE (`serie_id`, `inicio`);

ALTER TABLE `reservas` ADD CONSTRAINT ck_48 CHECK (fin > inicio AND tarifa_hora_aplicada >= 0 AND importe_total >= 0);

ALTER TABLE `reservas_externas` ADD CONSTRAINT uq_49 UNIQUE (`partido_vigente_id`);

ALTER TABLE `series_turnos_fijos` ADD CONSTRAINT ck_50 CHECK (fecha_final >= fecha_inicial AND desplazamiento_dia_fin IN (0,1));

ALTER TABLE `contactos_turno_fijo` ADD CONSTRAINT uq_51 UNIQUE (`serie_vigente_id`, `posicion_vigente`);

ALTER TABLE `contactos_turno_fijo` ADD CONSTRAINT uq_52 UNIQUE (`serie_vigente_id`, `telefono_vigente`);

ALTER TABLE `contactos_turno_fijo` ADD CONSTRAINT ck_53 CHECK (posicion IN (1,2));

ALTER TABLE `bloqueos_disponibilidad` ADD CONSTRAINT ck_54 CHECK (fin > inicio);

ALTER TABLE `recordatorios` ADD CONSTRAINT uq_55 UNIQUE (`clave_idempotencia`);

ALTER TABLE `recordatorios` ADD CONSTRAINT ck_56 CHECK ((reserva_id IS NULL) <> (serie_id IS NULL));

ALTER TABLE `vinculaciones_partido_reserva` ADD CONSTRAINT uq_57 UNIQUE (`partido_vigente_id`);

ALTER TABLE `vinculaciones_partido_reserva` ADD CONSTRAINT uq_58 UNIQUE (`reserva_vigente_id`);

ALTER TABLE `roles` ADD CONSTRAINT uq_59 UNIQUE (`codigo`);

ALTER TABLE `asignaciones_rol` ADD CONSTRAINT uq_60 UNIQUE (`usuario_activo_id`, `rol_activo_id`);

ALTER TABLE `asignaciones_administrativas` ADD CONSTRAINT uq_61 UNIQUE (`usuario_activo_id`);

ALTER TABLE `invitaciones_administrativas` ADD CONSTRAINT uq_62 UNIQUE (`hash_token`);

ALTER TABLE `invitaciones_administrativas` ADD CONSTRAINT uq_63 UNIQUE (`asignacion_vigente_id`);

ALTER TABLE `credenciales_temporales` ADD CONSTRAINT uq_64 UNIQUE (`asignacion_vigente_id`);

ALTER TABLE `configuraciones_totp` ADD CONSTRAINT uq_65 UNIQUE (`usuario_activo_id`);

ALTER TABLE `notificaciones` ADD CONSTRAINT ck_66 CHECK ((usuario_id IS NULL) <> (jugador_id IS NULL));

ALTER TABLE `envios_notificacion` ADD CONSTRAINT uq_67 UNIQUE (`clave_idempotencia`);
