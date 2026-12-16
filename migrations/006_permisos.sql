
USE convocados;

-- =============================================
-- CONVOCADOS
-- Migracion 006: permisos de la aplicacion
-- =============================================

-- 1. Catalogos de solo lectura

GRANT SELECT ON convocados.modalidades
TO 'convocados_app'@'127.0.0.1';

GRANT SELECT ON convocados.superficies
TO 'convocados_app'@'127.0.0.1';

GRANT SELECT ON convocados.roles
TO 'convocados_app'@'127.0.0.1';


-- 2. Auditoria protegida

GRANT SELECT, INSERT ON convocados.registros_auditoria
TO 'convocados_app'@'127.0.0.1';


-- 3. Historiales protegidos

GRANT SELECT, INSERT ON convocados.historial_participaciones
TO 'convocados_app'@'127.0.0.1';

GRANT SELECT, INSERT ON convocados.historial_recordatorios
TO 'convocados_app'@'127.0.0.1';

GRANT SELECT, INSERT ON convocados.historial_reservas
TO 'convocados_app'@'127.0.0.1';


-- 4. Permisos operativos por tabla

GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.acreditaciones_identidad TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.asignaciones_administrativas TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.asignaciones_rol TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.bloqueos_disponibilidad TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.calificaciones TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.canchas TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.codigos_recuperacion TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.configuraciones_totp TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.consentimientos TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.consolidaciones_partido TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.contactos_turno_fijo TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.credenciales_temporales TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.envios_notificacion TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.equipos_partido TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.equipos_permanentes TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.establecimientos TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.horarios_funcionamiento TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.importaciones_catalogo TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.incompatibilidades_cancha TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.integrantes_equipo TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.integrantes_solicitud TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.invitaciones_administrativas TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.invitaciones_equipo TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.jugadores TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.localidades TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.metodos_autenticacion TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.modalidades_cancha TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.modificaciones_partido TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.notificaciones TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.participaciones TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.partidos TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.reconfirmaciones TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.recordatorios TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.registros_asistencia TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.registros_importacion TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.reservas TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.reservas_externas TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.series_turnos_fijos TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.sesiones TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.solicitudes_eliminacion TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.solicitudes_participacion TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.tokens_seguridad TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.usuarios TO 'convocados_app'@'127.0.0.1';
GRANT SELECT, INSERT, UPDATE, DELETE ON convocados.vinculaciones_partido_reserva TO 'convocados_app'@'127.0.0.1';


-- 5. Retirar los permisos generales de la base
-- Se ejecuta despues de conceder los permisos individuales.

REVOKE SELECT, INSERT, UPDATE, DELETE
ON convocados.*
FROM 'convocados_app'@'127.0.0.1';
