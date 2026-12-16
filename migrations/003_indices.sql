-- Convocados: borrador fisico para MySQL 8.0.42; ejecutar como administrador.
USE convocados;

CREATE INDEX `idx_partidos_1` ON `partidos` (`inicio`, `id`);

CREATE INDEX `idx_partidos_2` ON `partidos` (`modalidad_id`, `inicio`, `id`);

CREATE INDEX `idx_partidos_3` ON `partidos` (`cancha_id`, `inicio`);

CREATE INDEX `idx_partidos_4` ON `partidos` (`organizador_id`, `inicio`);

CREATE INDEX `idx_participaciones_5` ON `participaciones` (`partido_id`, `estado`);

CREATE INDEX `idx_participaciones_6` ON `participaciones` (`jugador_id`, `estado`, `partido_id`);

CREATE INDEX `idx_participaciones_7` ON `participaciones` (`equipo_partido_id`, `estado`);

CREATE INDEX `idx_solicitudes_participacion_8` ON `solicitudes_participacion` (`partido_id`, `estado`, `solicitado_en`);

CREATE INDEX `idx_solicitudes_participacion_9` ON `solicitudes_participacion` (`solicitante_id`, `partido_id`, `tipo`, `estado`);

CREATE INDEX `idx_solicitudes_participacion_10` ON `solicitudes_participacion` (`partido_id`, `solicitante_id`, `huella_integrantes`, `estado`);

CREATE INDEX `idx_reservas_11` ON `reservas` (`cancha_id`, `estado`, `inicio`, `fin`);

CREATE INDEX `idx_reservas_12` ON `reservas` (`titular_usuario_id`, `estado`, `inicio`, `fin`);

CREATE INDEX `idx_reservas_13` ON `reservas` (`cancha_id`, `inicio`, `id`);

CREATE INDEX `idx_reservas_14` ON `reservas` (`titular_usuario_id`, `inicio`, `id`);

CREATE INDEX `idx_reservas_15` ON `reservas` (`estado`, `inicio`);

CREATE INDEX `idx_recordatorios_16` ON `recordatorios` (`estado`, `previsto_en`);

CREATE INDEX `idx_recordatorios_17` ON `recordatorios` (`estado`, `vence_en`);

CREATE INDEX `idx_recordatorios_18` ON `recordatorios` (`reserva_id`, `tipo`, `estado`);

CREATE INDEX `idx_recordatorios_19` ON `recordatorios` (`serie_id`, `tipo`, `estado`);

CREATE INDEX `idx_recordatorios_20` ON `recordatorios` (`contacto_id`, `estado`);

CREATE INDEX `idx_recordatorios_21` ON `recordatorios` (`evento_reserva_id`);

CREATE INDEX `idx_envios_notificacion_22` ON `envios_notificacion` (`estado`, `proximo_intento_en`);

CREATE INDEX `idx_envios_notificacion_23` ON `envios_notificacion` (`notificacion_id`);

CREATE INDEX `idx_envios_notificacion_24` ON `envios_notificacion` (`usuario_id`, `creado_en`);

CREATE INDEX `idx_envios_notificacion_25` ON `envios_notificacion` (`token_seguridad_id`);

CREATE INDEX `idx_envios_notificacion_26` ON `envios_notificacion` (`asignacion_administrativa_id`);

CREATE INDEX `idx_registros_auditoria_27` ON `registros_auditoria` (`actor_usuario_id`, `fecha_evento`);

CREATE INDEX `idx_registros_auditoria_28` ON `registros_auditoria` (`tipo_recurso`, `recurso_id`, `fecha_evento`);

CREATE INDEX `idx_registros_auditoria_29` ON `registros_auditoria` (`fecha_evento`, `id`);

CREATE INDEX `idx_consolidaciones_partido_30` ON `consolidaciones_partido` (`estado`, `limite_en`);

CREATE INDEX `idx_solicitudes_eliminacion_31` ON `solicitudes_eliminacion` (`estado`, `limite_en`);

CREATE INDEX `idx_sesiones_32` ON `sesiones` (`estado`, `vence_en`);

CREATE INDEX `idx_tokens_seguridad_33` ON `tokens_seguridad` (`estado`, `vence_en`);

CREATE INDEX `idx_invitaciones_equipo_34` ON `invitaciones_equipo` (`estado`, `vence_en`);

CREATE INDEX `idx_invitaciones_administrativas_35` ON `invitaciones_administrativas` (`estado`, `vence_en`);

CREATE INDEX `idx_credenciales_temporales_36` ON `credenciales_temporales` (`estado`, `vence_en`);

CREATE INDEX `idx_notificaciones_37` ON `notificaciones` (`usuario_id`, `creado_en`);

CREATE INDEX `idx_notificaciones_38` ON `notificaciones` (`jugador_id`, `partido_id`, `creado_en`);

CREATE INDEX `idx_bloqueos_disponibilidad_39` ON `bloqueos_disponibilidad` (`cancha_id`, `estado`, `inicio`, `fin`);

CREATE INDEX `idx_series_turnos_fijos_40` ON `series_turnos_fijos` (`estado`, `fecha_final`);

CREATE INDEX `idx_establecimientos_41` ON `establecimientos` (`localidad_id`, `estado`);

CREATE INDEX `idx_canchas_42` ON `canchas` (`establecimiento_id`, `estado`);

CREATE INDEX `idx_canchas_43` ON `canchas` (`superficie_id`, `estado`);

CREATE INDEX `idx_jugadores_44` ON `jugadores` (`localidad_id`);

CREATE INDEX `idx_metodos_autenticacion_45` ON `metodos_autenticacion` (`usuario_id`);

CREATE INDEX `idx_sesiones_46` ON `sesiones` (`usuario_id`);

CREATE INDEX `idx_tokens_seguridad_47` ON `tokens_seguridad` (`usuario_id`);

CREATE INDEX `idx_tokens_seguridad_48` ON `tokens_seguridad` (`jugador_id`);

CREATE INDEX `idx_tokens_seguridad_49` ON `tokens_seguridad` (`partido_id`);

CREATE INDEX `idx_solicitudes_eliminacion_50` ON `solicitudes_eliminacion` (`usuario_id`);

CREATE INDEX `idx_acreditaciones_identidad_51` ON `acreditaciones_identidad` (`usuario_id`);

CREATE INDEX `idx_acreditaciones_identidad_52` ON `acreditaciones_identidad` (`jugador_id`);

CREATE INDEX `idx_solicitudes_participacion_53` ON `solicitudes_participacion` (`equipo_permanente_id`);

CREATE INDEX `idx_integrantes_solicitud_54` ON `integrantes_solicitud` (`jugador_id`);

CREATE INDEX `idx_integrantes_solicitud_55` ON `integrantes_solicitud` (`integrante_equipo_id`);

CREATE INDEX `idx_historial_participaciones_56` ON `historial_participaciones` (`participacion_id`);

CREATE INDEX `idx_historial_participaciones_57` ON `historial_participaciones` (`solicitud_id`);

CREATE INDEX `idx_historial_participaciones_58` ON `historial_participaciones` (`actor_usuario_id`);

CREATE INDEX `idx_modificaciones_partido_59` ON `modificaciones_partido` (`actor_usuario_id`);

CREATE INDEX `idx_reconfirmaciones_60` ON `reconfirmaciones` (`participacion_id`);

CREATE INDEX `idx_reconfirmaciones_61` ON `reconfirmaciones` (`actor_usuario_id`);

CREATE INDEX `idx_reconfirmaciones_62` ON `reconfirmaciones` (`partido_id`);

CREATE INDEX `idx_equipos_permanentes_63` ON `equipos_permanentes` (`creador_id`);

CREATE INDEX `idx_equipos_permanentes_64` ON `equipos_permanentes` (`modalidad_id`);

CREATE INDEX `idx_integrantes_equipo_65` ON `integrantes_equipo` (`equipo_id`);

CREATE INDEX `idx_integrantes_equipo_66` ON `integrantes_equipo` (`jugador_id`);

CREATE INDEX `idx_invitaciones_equipo_67` ON `invitaciones_equipo` (`equipo_id`);

CREATE INDEX `idx_registros_asistencia_68` ON `registros_asistencia` (`consolidacion_id`);

CREATE INDEX `idx_registros_asistencia_69` ON `registros_asistencia` (`actor_usuario_id`);

CREATE INDEX `idx_registros_asistencia_70` ON `registros_asistencia` (`partido_id`);

CREATE INDEX `idx_calificaciones_71` ON `calificaciones` (`participacion_receptor_id`);

CREATE INDEX `idx_calificaciones_72` ON `calificaciones` (`consolidacion_id`);

CREATE INDEX `idx_calificaciones_73` ON `calificaciones` (`partido_id`);

CREATE INDEX `idx_modalidades_cancha_74` ON `modalidades_cancha` (`modalidad_id`);

CREATE INDEX `idx_incompatibilidades_cancha_75` ON `incompatibilidades_cancha` (`cancha_b_id`);

CREATE INDEX `idx_horarios_funcionamiento_76` ON `horarios_funcionamiento` (`cancha_id`);

CREATE INDEX `idx_importaciones_catalogo_77` ON `importaciones_catalogo` (`gestor_id`);

CREATE INDEX `idx_registros_importacion_78` ON `registros_importacion` (`importacion_id`);

CREATE INDEX `idx_registros_importacion_79` ON `registros_importacion` (`establecimiento_id`);

CREATE INDEX `idx_registros_importacion_80` ON `registros_importacion` (`cancha_id`);

CREATE INDEX `idx_historial_reservas_81` ON `historial_reservas` (`reserva_id`);

CREATE INDEX `idx_historial_reservas_82` ON `historial_reservas` (`actor_usuario_id`);

CREATE INDEX `idx_reservas_externas_83` ON `reservas_externas` (`partido_id`);

CREATE INDEX `idx_reservas_externas_84` ON `reservas_externas` (`cancha_id`);

CREATE INDEX `idx_series_turnos_fijos_85` ON `series_turnos_fijos` (`cancha_id`);

CREATE INDEX `idx_contactos_turno_fijo_86` ON `contactos_turno_fijo` (`serie_id`);

CREATE INDEX `idx_bloqueos_disponibilidad_87` ON `bloqueos_disponibilidad` (`actor_usuario_id`);

CREATE INDEX `idx_recordatorios_88` ON `recordatorios` (`recordatorio_sustituido_id`);

CREATE INDEX `idx_historial_recordatorios_89` ON `historial_recordatorios` (`recordatorio_id`);

CREATE INDEX `idx_historial_recordatorios_90` ON `historial_recordatorios` (`actor_usuario_id`);

CREATE INDEX `idx_asignaciones_rol_91` ON `asignaciones_rol` (`usuario_id`);

CREATE INDEX `idx_asignaciones_rol_92` ON `asignaciones_rol` (`rol_id`);

CREATE INDEX `idx_asignaciones_administrativas_93` ON `asignaciones_administrativas` (`usuario_id`);

CREATE INDEX `idx_asignaciones_administrativas_94` ON `asignaciones_administrativas` (`establecimiento_id`);

CREATE INDEX `idx_asignaciones_administrativas_95` ON `asignaciones_administrativas` (`gestor_otorgante_id`);

CREATE INDEX `idx_invitaciones_administrativas_96` ON `invitaciones_administrativas` (`asignacion_id`);

CREATE INDEX `idx_credenciales_temporales_97` ON `credenciales_temporales` (`asignacion_id`);

CREATE INDEX `idx_configuraciones_totp_98` ON `configuraciones_totp` (`usuario_id`);

CREATE INDEX `idx_codigos_recuperacion_99` ON `codigos_recuperacion` (`configuracion_totp_id`);

CREATE INDEX `idx_notificaciones_100` ON `notificaciones` (`partido_id`);

CREATE INDEX `idx_vinculaciones_partido_reserva_101` ON `vinculaciones_partido_reserva` (`partido_id`);

CREATE INDEX `idx_vinculaciones_partido_reserva_102` ON `vinculaciones_partido_reserva` (`reserva_id`);

CREATE INDEX `idx_participaciones_103` ON `participaciones` (`equipo_partido_id`, `partido_id`);

CREATE INDEX `idx_reconfirmaciones_104` ON `reconfirmaciones` (`modificacion_id`, `partido_id`);

CREATE INDEX `idx_reconfirmaciones_105` ON `reconfirmaciones` (`participacion_id`, `partido_id`);

CREATE INDEX `idx_registros_asistencia_106` ON `registros_asistencia` (`participacion_id`, `partido_id`);

CREATE INDEX `idx_registros_asistencia_107` ON `registros_asistencia` (`consolidacion_id`, `partido_id`);

CREATE INDEX `idx_calificaciones_108` ON `calificaciones` (`participacion_emisor_id`, `partido_id`);

CREATE INDEX `idx_calificaciones_109` ON `calificaciones` (`participacion_receptor_id`, `partido_id`);

CREATE INDEX `idx_calificaciones_110` ON `calificaciones` (`consolidacion_id`, `partido_id`);
