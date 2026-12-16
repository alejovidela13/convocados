
USE convocados;

SET NAMES utf8mb4;

START TRANSACTION;

-- =============================================
-- 1. Modalidades de fútbol
-- =============================================

INSERT INTO modalidades
    (denominacion, jugadores_por_equipo)
VALUES
    ('Fútbol 5', 5),
    ('Fútbol 7', 7),
    ('Fútbol 8', 8),
    ('Fútbol 11', 11);

-- =============================================
-- 2. Superficies de canchas
-- =============================================

INSERT INTO superficies
    (denominacion, descripcion)
VALUES
    ('cesped_natural', 'Césped natural'),
    ('cesped_sintetico', 'Césped sintético'),
    ('parquet', 'Superficie de madera o parquet'),
    ('baldosa_o_cemento', 'Superficie de baldosa o cemento'),
    ('baldosa_parquet_o_cemento',
     'Superficie sin determinar entre baldosa, parquet o cemento');

-- =============================================
-- 3. Roles del sistema
-- =============================================

INSERT INTO roles
    (codigo, nombre, descripcion)
VALUES
    (
        'usuario_registrado',
        'Usuario registrado',
        'Puede participar y organizar partidos.'
    ),
    (
        'administrador_establecimiento',
        'Administrador de establecimiento',
        'Gestiona las canchas y reservas de su establecimiento autorizado.'
    ),
    (
        'gestor_interno',
        'Gestor interno',
        'Gestiona el catálogo y los permisos administrativos de Convocados.'
    );

COMMIT;
