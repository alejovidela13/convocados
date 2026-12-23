package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/alejovidela13/convocados/internal/models"
)

type AsignacionRolRepository struct {
	db DBTX
}

func NewAsignacionRolRepository(db DBTX) *AsignacionRolRepository {
	return &AsignacionRolRepository{db: db}
}

const columnasAsignacionRol = `
	id,
	usuario_id,
	rol_id,
	estado,
	asignado_en,
	revocado_en,
	motivo,
	usuario_activo_id,
	rol_activo_id
`

type CrearAsignacionRolParams struct {
	UsuarioID  uint64
	RolID      uint64
	AsignadoEn time.Time
	Motivo     *string
}

// Crear registra una asignacion activa.
// El servicio debe bloquear previamente al usuario
// y comprobar que la asignacion esta autorizada.
func (r *AsignacionRolRepository) Crear(
	ctx context.Context,
	params CrearAsignacionRolParams,
) (uint64, error) {

	if _, ok := r.db.(*sql.Tx); !ok {
		return 0, fmt.Errorf(
			"asignar un rol requiere una transaccion",
		)
	}

	const consulta = `
		INSERT INTO asignaciones_rol (
			usuario_id,
			rol_id,
			estado,
			asignado_en,
			motivo
		)
		VALUES (?, ?, ?, ?, ?)
	`

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		params.UsuarioID,
		params.RolID,
		models.EstadoAsignacionRolActiva,
		params.AsignadoEn.UTC(),
		params.Motivo,
	)

	if err != nil {
		return 0, fmt.Errorf(
			"asignar rol: %w", clasificarError(err),
		)
	}

	return obtenerIDInsertado(resultado)
}

func (r *AsignacionRolRepository) ObtenerPorID(
	ctx context.Context,
	id uint64,
) (*models.AsignacionRol, error) {

	consulta := `
		SELECT ` + columnasAsignacionRol + `
		FROM asignaciones_rol
		WHERE id = ?
	`

	return leerAsignacionRol(
		r.db.QueryRowContext(ctx, consulta, id),
	)
}

func (r *AsignacionRolRepository) ObtenerPorIDParaActualizar(
	ctx context.Context,
	id uint64,
) (*models.AsignacionRol, error) {

	if _, ok := r.db.(*sql.Tx); !ok {
		return nil, fmt.Errorf(
			"bloquear asignacion requiere una transaccion",
		)
	}

	consulta := `
		SELECT ` + columnasAsignacionRol + `
		FROM asignaciones_rol
		WHERE id = ?
		FOR UPDATE
	`

	return leerAsignacionRol(
		r.db.QueryRowContext(ctx, consulta, id),
	)
}

func (r *AsignacionRolRepository) ObtenerActiva(
	ctx context.Context,
	usuarioID uint64,
	rolID uint64,
) (*models.AsignacionRol, error) {

	consulta := `
		SELECT ` + columnasAsignacionRol + `
		FROM asignaciones_rol
		WHERE usuario_activo_id = ?
		AND rol_activo_id = ?
		AND revocado_en IS NULL
	`

	return leerAsignacionRol(
		r.db.QueryRowContext(
			ctx, consulta, usuarioID, rolID,
		),
	)
}

func (r *AsignacionRolRepository) TieneRolActivo(
	ctx context.Context,
	usuarioID uint64,
	codigo string,
) (bool, error) {

	const consulta = `
		SELECT EXISTS (
			SELECT 1
			FROM asignaciones_rol ar
			INNER JOIN roles r
				ON r.id = ar.rol_id
			WHERE ar.usuario_id = ?
			AND r.codigo = ?
			AND ar.estado = ?
			AND ar.revocado_en IS NULL
		)
	`

	var existe bool

	err := r.db.QueryRowContext(
		ctx,
		consulta,
		usuarioID,
		codigo,
		models.EstadoAsignacionRolActiva,
	).Scan(&existe)

	if err != nil {
		return false, fmt.Errorf(
			"comprobar rol activo: %w",
			clasificarError(err),
		)
	}

	return existe, nil
}

func (r *AsignacionRolRepository) ListarPorUsuario(
	ctx context.Context,
	usuarioID uint64,
) ([]models.AsignacionRol, error) {

	consulta := `
		SELECT ` + columnasAsignacionRol + `
		FROM asignaciones_rol
		WHERE usuario_id = ?
		ORDER BY asignado_en DESC, id DESC
	`

	filas, err := r.db.QueryContext(
		ctx, consulta, usuarioID,
	)
	if err != nil {
		return nil, clasificarError(err)
	}
	defer filas.Close()

	asignaciones := make([]models.AsignacionRol, 0)

	for filas.Next() {
		asignacion, err := leerAsignacionRol(filas)
		if err != nil {
			return nil, err
		}

		asignaciones = append(asignaciones, *asignacion)
	}

	if err := filas.Err(); err != nil {
		return nil, clasificarError(err)
	}

	return asignaciones, nil
}

// Revocar conserva la asignacion como registro historico.
func (r *AsignacionRolRepository) Revocar(
	ctx context.Context,
	id uint64,
	estadoRevocado string,
	motivo *string,
	fecha time.Time,
) error {

	if _, ok := r.db.(*sql.Tx); !ok {
		return fmt.Errorf(
			"revocar rol requiere una transaccion",
		)
	}

	if estadoRevocado == "" ||
		estadoRevocado == models.EstadoAsignacionRolActiva {
		return ErrRestriccion
	}

	asignacion, err := r.ObtenerPorIDParaActualizar(ctx, id)
	if err != nil {
		return err
	}

	if asignacion.RevocadoEn != nil {
		return nil
	}

	if !asignacion.EstaActiva() {
		return ErrConflictoConcurrente
	}

	fecha = fecha.UTC()

	if fecha.Before(asignacion.AsignadoEn) {
		return ErrRestriccion
	}

	const consulta = `
		UPDATE asignaciones_rol
		SET estado = ?,
			revocado_en = ?,
			motivo = ?
		WHERE id = ?
		AND estado = ?
		AND revocado_en IS NULL
	`

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		estadoRevocado,
		fecha,
		motivo,
		id,
		models.EstadoAsignacionRolActiva,
	)

	if err != nil {
		return fmt.Errorf(
			"revocar rol: %w", clasificarError(err),
		)
	}

	cantidad, err := resultado.RowsAffected()
	if err != nil {
		return clasificarError(err)
	}

	if cantidad != 1 {
		return ErrConflictoConcurrente
	}

	return nil
}

func leerAsignacionRol(
	fila scanner,
) (*models.AsignacionRol, error) {

	var asignacion models.AsignacionRol

	err := fila.Scan(
		&asignacion.ID,
		&asignacion.UsuarioID,
		&asignacion.RolID,
		&asignacion.Estado,
		&asignacion.AsignadoEn,
		&asignacion.RevocadoEn,
		&asignacion.Motivo,
		&asignacion.UsuarioActivoID,
		&asignacion.RolActivoID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"leer asignacion de rol: %w",
			clasificarError(err),
		)
	}

	return &asignacion, nil
}
