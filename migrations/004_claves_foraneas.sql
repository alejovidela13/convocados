-- Convocados: borrador fisico para MySQL 8.0.42; ejecutar como administrador.
USE convocados;

ALTER TABLE `jugadores` ADD CONSTRAINT fk_simple_1 FOREIGN KEY (`usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `jugadores` ADD CONSTRAINT fk_simple_2 FOREIGN KEY (`localidad_id`) REFERENCES `localidades` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `metodos_autenticacion` ADD CONSTRAINT fk_simple_3 FOREIGN KEY (`usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `sesiones` ADD CONSTRAINT fk_simple_4 FOREIGN KEY (`usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `tokens_seguridad` ADD CONSTRAINT fk_simple_5 FOREIGN KEY (`usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `tokens_seguridad` ADD CONSTRAINT fk_simple_6 FOREIGN KEY (`jugador_id`) REFERENCES `jugadores` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `tokens_seguridad` ADD CONSTRAINT fk_simple_7 FOREIGN KEY (`partido_id`) REFERENCES `partidos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `solicitudes_eliminacion` ADD CONSTRAINT fk_simple_8 FOREIGN KEY (`usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `acreditaciones_identidad` ADD CONSTRAINT fk_simple_9 FOREIGN KEY (`usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `acreditaciones_identidad` ADD CONSTRAINT fk_simple_10 FOREIGN KEY (`jugador_id`) REFERENCES `jugadores` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `partidos` ADD CONSTRAINT fk_simple_11 FOREIGN KEY (`organizador_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `partidos` ADD CONSTRAINT fk_simple_12 FOREIGN KEY (`cancha_id`) REFERENCES `canchas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `partidos` ADD CONSTRAINT fk_simple_13 FOREIGN KEY (`modalidad_id`) REFERENCES `modalidades` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `solicitudes_participacion` ADD CONSTRAINT fk_simple_14 FOREIGN KEY (`partido_id`) REFERENCES `partidos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `solicitudes_participacion` ADD CONSTRAINT fk_simple_15 FOREIGN KEY (`solicitante_id`) REFERENCES `jugadores` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `solicitudes_participacion` ADD CONSTRAINT fk_simple_16 FOREIGN KEY (`equipo_permanente_id`) REFERENCES `equipos_permanentes` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `integrantes_solicitud` ADD CONSTRAINT fk_simple_17 FOREIGN KEY (`solicitud_id`) REFERENCES `solicitudes_participacion` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `integrantes_solicitud` ADD CONSTRAINT fk_simple_18 FOREIGN KEY (`jugador_id`) REFERENCES `jugadores` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `integrantes_solicitud` ADD CONSTRAINT fk_simple_19 FOREIGN KEY (`integrante_equipo_id`) REFERENCES `integrantes_equipo` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `participaciones` ADD CONSTRAINT fk_simple_20 FOREIGN KEY (`partido_id`) REFERENCES `partidos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `participaciones` ADD CONSTRAINT fk_simple_21 FOREIGN KEY (`jugador_id`) REFERENCES `jugadores` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `participaciones` ADD CONSTRAINT fk_simple_22 FOREIGN KEY (`equipo_partido_id`) REFERENCES `equipos_partido` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `historial_participaciones` ADD CONSTRAINT fk_simple_23 FOREIGN KEY (`participacion_id`) REFERENCES `participaciones` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `historial_participaciones` ADD CONSTRAINT fk_simple_24 FOREIGN KEY (`solicitud_id`) REFERENCES `solicitudes_participacion` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `historial_participaciones` ADD CONSTRAINT fk_simple_25 FOREIGN KEY (`actor_usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `equipos_partido` ADD CONSTRAINT fk_simple_26 FOREIGN KEY (`partido_id`) REFERENCES `partidos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `modificaciones_partido` ADD CONSTRAINT fk_simple_27 FOREIGN KEY (`partido_id`) REFERENCES `partidos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `modificaciones_partido` ADD CONSTRAINT fk_simple_28 FOREIGN KEY (`actor_usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `reconfirmaciones` ADD CONSTRAINT fk_simple_29 FOREIGN KEY (`modificacion_id`) REFERENCES `modificaciones_partido` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `reconfirmaciones` ADD CONSTRAINT fk_simple_30 FOREIGN KEY (`participacion_id`) REFERENCES `participaciones` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `reconfirmaciones` ADD CONSTRAINT fk_simple_31 FOREIGN KEY (`actor_usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `reconfirmaciones` ADD CONSTRAINT fk_simple_32 FOREIGN KEY (`partido_id`) REFERENCES `partidos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `equipos_permanentes` ADD CONSTRAINT fk_simple_33 FOREIGN KEY (`creador_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `equipos_permanentes` ADD CONSTRAINT fk_simple_34 FOREIGN KEY (`modalidad_id`) REFERENCES `modalidades` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `integrantes_equipo` ADD CONSTRAINT fk_simple_35 FOREIGN KEY (`equipo_id`) REFERENCES `equipos_permanentes` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `integrantes_equipo` ADD CONSTRAINT fk_simple_36 FOREIGN KEY (`jugador_id`) REFERENCES `jugadores` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `integrantes_equipo` ADD CONSTRAINT fk_simple_37 FOREIGN KEY (`invitacion_id`) REFERENCES `invitaciones_equipo` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `invitaciones_equipo` ADD CONSTRAINT fk_simple_38 FOREIGN KEY (`equipo_id`) REFERENCES `equipos_permanentes` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `consentimientos` ADD CONSTRAINT fk_simple_39 FOREIGN KEY (`integrante_equipo_id`) REFERENCES `integrantes_equipo` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `registros_asistencia` ADD CONSTRAINT fk_simple_40 FOREIGN KEY (`participacion_id`) REFERENCES `participaciones` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `registros_asistencia` ADD CONSTRAINT fk_simple_41 FOREIGN KEY (`consolidacion_id`) REFERENCES `consolidaciones_partido` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `registros_asistencia` ADD CONSTRAINT fk_simple_42 FOREIGN KEY (`actor_usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `registros_asistencia` ADD CONSTRAINT fk_simple_43 FOREIGN KEY (`partido_id`) REFERENCES `partidos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `calificaciones` ADD CONSTRAINT fk_simple_44 FOREIGN KEY (`participacion_emisor_id`) REFERENCES `participaciones` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `calificaciones` ADD CONSTRAINT fk_simple_45 FOREIGN KEY (`participacion_receptor_id`) REFERENCES `participaciones` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `calificaciones` ADD CONSTRAINT fk_simple_46 FOREIGN KEY (`consolidacion_id`) REFERENCES `consolidaciones_partido` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `calificaciones` ADD CONSTRAINT fk_simple_47 FOREIGN KEY (`partido_id`) REFERENCES `partidos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `consolidaciones_partido` ADD CONSTRAINT fk_simple_48 FOREIGN KEY (`partido_id`) REFERENCES `partidos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `establecimientos` ADD CONSTRAINT fk_simple_49 FOREIGN KEY (`localidad_id`) REFERENCES `localidades` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `canchas` ADD CONSTRAINT fk_simple_50 FOREIGN KEY (`establecimiento_id`) REFERENCES `establecimientos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `canchas` ADD CONSTRAINT fk_simple_51 FOREIGN KEY (`superficie_id`) REFERENCES `superficies` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `modalidades_cancha` ADD CONSTRAINT fk_simple_52 FOREIGN KEY (`cancha_id`) REFERENCES `canchas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `modalidades_cancha` ADD CONSTRAINT fk_simple_53 FOREIGN KEY (`modalidad_id`) REFERENCES `modalidades` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `incompatibilidades_cancha` ADD CONSTRAINT fk_simple_54 FOREIGN KEY (`cancha_a_id`) REFERENCES `canchas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `incompatibilidades_cancha` ADD CONSTRAINT fk_simple_55 FOREIGN KEY (`cancha_b_id`) REFERENCES `canchas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `horarios_funcionamiento` ADD CONSTRAINT fk_simple_56 FOREIGN KEY (`cancha_id`) REFERENCES `canchas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `importaciones_catalogo` ADD CONSTRAINT fk_simple_57 FOREIGN KEY (`gestor_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `registros_importacion` ADD CONSTRAINT fk_simple_58 FOREIGN KEY (`importacion_id`) REFERENCES `importaciones_catalogo` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `registros_importacion` ADD CONSTRAINT fk_simple_59 FOREIGN KEY (`establecimiento_id`) REFERENCES `establecimientos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `registros_importacion` ADD CONSTRAINT fk_simple_60 FOREIGN KEY (`cancha_id`) REFERENCES `canchas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `reservas` ADD CONSTRAINT fk_simple_61 FOREIGN KEY (`cancha_id`) REFERENCES `canchas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `reservas` ADD CONSTRAINT fk_simple_62 FOREIGN KEY (`titular_usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `reservas` ADD CONSTRAINT fk_simple_63 FOREIGN KEY (`serie_id`) REFERENCES `series_turnos_fijos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `historial_reservas` ADD CONSTRAINT fk_simple_64 FOREIGN KEY (`reserva_id`) REFERENCES `reservas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `historial_reservas` ADD CONSTRAINT fk_simple_65 FOREIGN KEY (`actor_usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `reservas_externas` ADD CONSTRAINT fk_simple_66 FOREIGN KEY (`partido_id`) REFERENCES `partidos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `reservas_externas` ADD CONSTRAINT fk_simple_67 FOREIGN KEY (`cancha_id`) REFERENCES `canchas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `series_turnos_fijos` ADD CONSTRAINT fk_simple_68 FOREIGN KEY (`cancha_id`) REFERENCES `canchas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `contactos_turno_fijo` ADD CONSTRAINT fk_simple_69 FOREIGN KEY (`serie_id`) REFERENCES `series_turnos_fijos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `bloqueos_disponibilidad` ADD CONSTRAINT fk_simple_70 FOREIGN KEY (`cancha_id`) REFERENCES `canchas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `bloqueos_disponibilidad` ADD CONSTRAINT fk_simple_71 FOREIGN KEY (`actor_usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `recordatorios` ADD CONSTRAINT fk_simple_72 FOREIGN KEY (`reserva_id`) REFERENCES `reservas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `recordatorios` ADD CONSTRAINT fk_simple_73 FOREIGN KEY (`serie_id`) REFERENCES `series_turnos_fijos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `recordatorios` ADD CONSTRAINT fk_simple_74 FOREIGN KEY (`contacto_id`) REFERENCES `contactos_turno_fijo` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `recordatorios` ADD CONSTRAINT fk_simple_75 FOREIGN KEY (`recordatorio_sustituido_id`) REFERENCES `recordatorios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `recordatorios` ADD CONSTRAINT fk_simple_76 FOREIGN KEY (`evento_reserva_id`) REFERENCES `historial_reservas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `historial_recordatorios` ADD CONSTRAINT fk_simple_77 FOREIGN KEY (`recordatorio_id`) REFERENCES `recordatorios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `historial_recordatorios` ADD CONSTRAINT fk_simple_78 FOREIGN KEY (`actor_usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `asignaciones_rol` ADD CONSTRAINT fk_simple_79 FOREIGN KEY (`usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `asignaciones_rol` ADD CONSTRAINT fk_simple_80 FOREIGN KEY (`rol_id`) REFERENCES `roles` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `asignaciones_administrativas` ADD CONSTRAINT fk_simple_81 FOREIGN KEY (`usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `asignaciones_administrativas` ADD CONSTRAINT fk_simple_82 FOREIGN KEY (`establecimiento_id`) REFERENCES `establecimientos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `asignaciones_administrativas` ADD CONSTRAINT fk_simple_83 FOREIGN KEY (`gestor_otorgante_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `invitaciones_administrativas` ADD CONSTRAINT fk_simple_84 FOREIGN KEY (`asignacion_id`) REFERENCES `asignaciones_administrativas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `credenciales_temporales` ADD CONSTRAINT fk_simple_85 FOREIGN KEY (`asignacion_id`) REFERENCES `asignaciones_administrativas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `configuraciones_totp` ADD CONSTRAINT fk_simple_86 FOREIGN KEY (`usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `codigos_recuperacion` ADD CONSTRAINT fk_simple_87 FOREIGN KEY (`configuracion_totp_id`) REFERENCES `configuraciones_totp` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `registros_auditoria` ADD CONSTRAINT fk_simple_88 FOREIGN KEY (`actor_usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `notificaciones` ADD CONSTRAINT fk_simple_89 FOREIGN KEY (`usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `notificaciones` ADD CONSTRAINT fk_simple_90 FOREIGN KEY (`jugador_id`) REFERENCES `jugadores` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `notificaciones` ADD CONSTRAINT fk_simple_91 FOREIGN KEY (`partido_id`) REFERENCES `partidos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `envios_notificacion` ADD CONSTRAINT fk_simple_92 FOREIGN KEY (`notificacion_id`) REFERENCES `notificaciones` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `envios_notificacion` ADD CONSTRAINT fk_simple_93 FOREIGN KEY (`token_seguridad_id`) REFERENCES `tokens_seguridad` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `envios_notificacion` ADD CONSTRAINT fk_simple_94 FOREIGN KEY (`asignacion_administrativa_id`) REFERENCES `asignaciones_administrativas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `envios_notificacion` ADD CONSTRAINT fk_simple_95 FOREIGN KEY (`usuario_id`) REFERENCES `usuarios` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `vinculaciones_partido_reserva` ADD CONSTRAINT fk_simple_96 FOREIGN KEY (`partido_id`) REFERENCES `partidos` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `vinculaciones_partido_reserva` ADD CONSTRAINT fk_simple_97 FOREIGN KEY (`reserva_id`) REFERENCES `reservas` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `participaciones` ADD CONSTRAINT fk_comp_13 FOREIGN KEY (`equipo_partido_id`, `partido_id`) REFERENCES `equipos_partido` (`id`, `partido_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `reconfirmaciones` ADD CONSTRAINT fk_comp_20 FOREIGN KEY (`modificacion_id`, `partido_id`) REFERENCES `modificaciones_partido` (`id`, `partido_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `reconfirmaciones` ADD CONSTRAINT fk_comp_21 FOREIGN KEY (`participacion_id`, `partido_id`) REFERENCES `participaciones` (`id`, `partido_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `registros_asistencia` ADD CONSTRAINT fk_comp_28 FOREIGN KEY (`participacion_id`, `partido_id`) REFERENCES `participaciones` (`id`, `partido_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `registros_asistencia` ADD CONSTRAINT fk_comp_29 FOREIGN KEY (`consolidacion_id`, `partido_id`) REFERENCES `consolidaciones_partido` (`id`, `partido_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `calificaciones` ADD CONSTRAINT fk_comp_31 FOREIGN KEY (`participacion_emisor_id`, `partido_id`) REFERENCES `participaciones` (`id`, `partido_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `calificaciones` ADD CONSTRAINT fk_comp_32 FOREIGN KEY (`participacion_receptor_id`, `partido_id`) REFERENCES `participaciones` (`id`, `partido_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `calificaciones` ADD CONSTRAINT fk_comp_33 FOREIGN KEY (`consolidacion_id`, `partido_id`) REFERENCES `consolidaciones_partido` (`id`, `partido_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;
