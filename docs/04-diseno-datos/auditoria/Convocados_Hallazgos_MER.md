# Convocados — revisión individual del MER

Resultado: contraste inicial de 237 elementos con referencias RI específicas; no equivale a pruebas de implementación ni a cierre semántico exhaustivo de cada flujo.

## H01 — Historial de reincorporaciones

REL-022 solo permite una solicitud por participación; ENT-12 no referencia solicitud. Conservar REL-022 como origen vigente y añadir relación opcional ENT-12→ENT-09 para cada aceptación histórica.

Fuentes: CU-PA-13 CU-PA-15 CU-PA-22 RF-PA-04 RF-PA-06 CA-37 CA-41.

## H02 — Correo de verificación y activación

REL-079 exige notificación interna para cada envío. Permitir envío transaccional autónomo con finalidad, destinatario protegido y referencia a token o asignación; cuenta pendiente no equivale a cuenta activa.

Fuentes: CU-US-01 CU-US-02 CU-US-06 CU-US-14 CU-PE-04 CU-PE-16 RF-US-01 RF-US-02 RF-US-08 RF-PE-01 CA-22.

## H03 — Recordatorios y cambios de precio

RI-106 a 108 no expresan inicio a medianoche anterior, atraso hasta inicio, omisión por cancelación, ni aviso independiente tras cambio de precio. Añadir estas condiciones y aviso de renovación siete días antes.

Fuentes: RF-RS-05 RF-RS-07 RF-RS-09 CU-RS-13 CU-RS-16 CU-RS-17 CU-RS-18 CU-RS-26 CA-10 CA-15 CA-45.

## H04 — Capacidad por lado y rival completo

RI-022 limita el total, no cada lado; RI-050 no expresa rival completo exactamente igual a modalidad. Añadir límites por equipo y validación de composición rival.

Fuentes: RF-EQ-03 RF-EQ-04 CU-PA-06 CU-EQ-12 CU-EQ-13 CU-EQ-15 CA-04.

## H05 — Conservación y auditoría

ENT-02 correo obligatorio y ENT-46 secreto obligatorio contradicen eliminación de identificadores y secretos antiguos; RI-124 no expresa retención 12 meses. Condicionar obligatoriedad a estado y fijar retención aprobada.

Fuentes: RF-US-09 RF-PE-04 RNF-05 CU-US-16 CU-PE-15 CA-33 CA-35.

## H06 — Turnos nocturnos

ENT-30 tiene desplazamiento de día, ENT-36 no. Añadir desplazamiento de fin a serie semanal y usar fechas completas.

Fuentes: RF-RS-07 CU-RS-11 CU-RS-12.

## H07 — Reglas de visibilidad y activación

RI-130 es genérica; expresar acceso a invitados limitado a participantes/organizador, correo verificado antes de activar, sustitución de correo solo tras verificar y gestión de membresía invitada solo tras registro acreditado.

Fuentes: RF-US-01 RF-US-05 RF-US-08 RF-EQ-06 CU-US-02 CU-US-10 CU-US-14 CU-EQ-16 CA-22 CA-25.

## H08 — Consistencia de relaciones

REL-084 atribuye otorgamiento o revocación a un único gestor; registrar actores de cada evento mediante ENT-48. REL-025 y REL-028 requieren igualdad de partido; REL-042/043 requieren consolidación del mismo partido.

Fuentes: RF-PE-04 RF-PA-07 RF-RE-04 CU-PE-08 CU-PA-18 CU-RE-05.

## H09 — Reservas y cálculo

RI-099 no exige titular coincidente, cancha e intervalo exactos ni una única declaración externa vigente. Explicitar estos requisitos y cálculo proporcional de tarifa y estimado por capacidad.

Fuentes: RF-PA-07 RF-PA-09 RF-RS-01 CU-RS-03 CU-PA-17 CA-13 CA-34.

## H10 — Asistencia y publicación

RI-054 no explicita última baja, límite exacto de una hora, promedio simple, cantidad, sin valoración ni conservación de promedio ante cierre fallido. Incorporar condiciones explícitas.

Fuentes: RF-RE-02 RF-RE-04 CU-RE-04 CU-RE-09 CU-RE-10 CA-07 CA-41 CA-42.

## Decisión de cierre

No modificar automáticamente la línea base: los hallazgos deben trasladarse al catálogo, reglas, diccionario y diagramas antes de declarar cierre definitivo. Los mecanismos físicos y pruebas quedan para el diseño relacional.
