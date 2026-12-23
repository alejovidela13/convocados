package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/alejovidela13/convocados/internal/models"
)

type SolicitudEliminacionRepository struct {
	db DBTX
}

func NewSolicitudEliminacionRepository(db DBTX) *SolicitudEliminacionRepository {
	return &SolicitudEliminacionRepository{db: db}
}

const columnasSolicitudEliminacion = `
	id,
	usuario_id,
	solicitado_en,
	limite_en,
	estado,
	estado_anterior,
	desistido_en,
	ejecutado_en,
	conservacion_excepcional,
	usuario_pendiente_id
`

type CrearSolicitudEliminacionParams struct {
	UsuarioID      uint64
	SolicitadoEn   time.Time
	LimiteEn       time.Time
	EstadoAnterior string
}

func (r *SolicitudEliminacionRepository) Crear(
	ctx context.Context,
	params CrearSolicitudEliminacionParams,
) (uint64, error) {

	if _, ok := r.db.(*sql.Tx); !ok {
		return 0, fmt.Errorf(
			"crear solicitud requiere una transaccion",
		)
	}

	if !params.LimiteEn.After(params.SolicitadoEn) ||
		params.EstadoAnterior == "" {
		return 0, ErrRestriccion
	}

	const consulta = `
		INSERT INTO solicitudes_eliminacion (
			usuario_id,
			solicitado_en,
			limite_en,
			estado,
			estado_anterior
		)
		VALUES (?, ?, ?, ?, ?)
	`

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		params.UsuarioID,
		params.SolicitadoEn.UTC(),
		params.LimiteEn.UTC(),
		models.EstadoSolicitudEliminacionPendiente,
		params.EstadoAnterior,
	)

	if err != nil {
		return 0, fmt.Errorf(
			"crear solicitud de eliminacion: %w",
			clasificarError(err),
		)
	}

	return obtenerIDInsertado(resultado)
}

func (r *SolicitudEliminacionRepository) ObtenerPorID(
	ctx context.Context,
	id uint64,
) (*models.SolicitudEliminacion, error) {

	consulta := `
		SELECT ` + columnasSolicitudEliminacion + `
		FROM solicitudes_eliminacion
		WHERE id = ?
	`

	return leerSolicitudEliminacion(
		r.db.QueryRowContext(ctx, consulta, id),
	)
}

func (r *SolicitudEliminacionRepository) ObtenerPorIDParaActualizar(
	ctx context.Context,
	id uint64,
) (*models.SolicitudEliminacion, error) {

	if _, ok := r.db.(*sql.Tx); !ok {
		return nil, fmt.Errorf(
			"bloquear solicitud requiere una transaccion",
		)
	}

	consulta := `
		SELECT ` + columnasSolicitudEliminacion + `
		FROM solicitudes_eliminacion
		WHERE id = ?
		FOR UPDATE
	`

	return leerSolicitudEliminacion(
		r.db.QueryRowContext(ctx, consulta, id),
	)
}

func (r *SolicitudEliminacionRepository) ObtenerPendientePorUsuario(
	ctx context.Context,
	usuarioID uint64,
) (*models.SolicitudEliminacion, error) {

	consulta := `
		SELECT ` + columnasSolicitudEliminacion + `
		FROM solicitudes_eliminacion
		WHERE usuario_pendiente_id = ?
		AND desistido_en IS NULL
		AND ejecutado_en IS NULL
	`

	return leerSolicitudEliminacion(
		r.db.QueryRowContext(ctx, consulta, usuarioID),
	)
}

// ListarPendientesVencidas permite identificar
// solicitudes cuyo plazo ya se cumplio.
func (r *SolicitudEliminacionRepository) ListarPendientesVencidas(
	ctx context.Context,
	ahora time.Time,
	limite int,
) ([]models.SolicitudEliminacion, error) {

	if limite < 1 || limite > 1000 {
		return nil, ErrRestriccion
	}

	consulta := `
		SELECT ` + columnasSolicitudEliminacion + `
		FROM solicitudes_eliminacion
		WHERE estado = ?
		AND limite_en <= ?
		AND desistido_en IS NULL
		AND ejecutado_en IS NULL
		ORDER BY limite_en ASC, id ASC
		LIMIT ?
	`

	filas, err := r.db.QueryContext(
		ctx,
		consulta,
		models.EstadoSolicitudEliminacionPendiente,
		ahora.UTC(),
		limite,
	)

	if err != nil {
		return nil, clasificarError(err)
	}
	defer filas.Close()

	solicitudes := make([]models.SolicitudEliminacion, 0)

	for filas.Next() {
		solicitud, err := leerSolicitudEliminacion(filas)
		if err != nil {
			return nil, err
		}

		solicitudes = append(solicitudes, *solicitud)
	}

	if err := filas.Err(); err != nil {
		return nil, clasificarError(err)
	}

	return solicitudes, nil
}

// Desistir registra la cancelacion de una solicitud
// antes del cumplimiento de su plazo.
func (r *SolicitudEliminacionRepository) Desistir(
	ctx context.Context,
	id uint64,
	estadoFinal string,
	fecha time.Time,
) error {

	if _, ok := r.db.(*sql.Tx); !ok {
		return fmt.Errorf(
			"desistir requiere una transaccion",
		)
	}

	if estadoFinal == "" ||
		estadoFinal == models.EstadoSolicitudEliminacionPendiente {
		return ErrRestriccion
	}

	const consulta = `
		UPDATE solicitudes_eliminacion
		SET estado = ?,
			desistido_en = ?
		WHERE id = ?
		AND estado = ?
		AND desistido_en IS NULL
		AND ejecutado_en IS NULL
		AND solicitado_en <= ?
		AND limite_en > ?
	`

	fecha = fecha.UTC()

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		estadoFinal,
		fecha,
		id,
		models.EstadoSolicitudEliminacionPendiente,
		fecha,
		fecha,
	)

	return comprobarCambioSolicitudEliminacion(resultado, err)
}

// MarcarEjecutada debe utilizarse en la misma
// transaccion que las operaciones de eliminacion
// o anonimización correspondientes.
func (r *SolicitudEliminacionRepository) MarcarEjecutada(
	ctx context.Context,
	id uint64,
	estadoFinal string,
	conservacionExcepcional *string,
	fecha time.Time,
) error {

	if _, ok := r.db.(*sql.Tx); !ok {
		return fmt.Errorf(
			"marcar eliminacion requiere una transaccion",
		)
	}

	if estadoFinal == "" ||
		estadoFinal == models.EstadoSolicitudEliminacionPendiente {
		return ErrRestriccion
	}

	const consulta = `
		UPDATE solicitudes_eliminacion
		SET estado = ?,
			ejecutado_en = ?,
			conservacion_excepcional = ?
		WHERE id = ?
		AND estado = ?
		AND desistido_en IS NULL
		AND ejecutado_en IS NULL
		AND limite_en <= ?
	`

	fecha = fecha.UTC()

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		estadoFinal,
		fecha,
		conservacionExcepcional,
		id,
		models.EstadoSolicitudEliminacionPendiente,
		fecha,
	)

	return comprobarCambioSolicitudEliminacion(resultado, err)
}

func comprobarCambioSolicitudEliminacion(
	resultado sql.Result,
	err error,
) error {

	if err != nil {
		return fmt.Errorf(
			"actualizar solicitud: %w",
			clasificarError(err),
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

func leerSolicitudEliminacion(
	fila scanner,
) (*models.SolicitudEliminacion, error) {

	var solicitud models.SolicitudEliminacion

	err := fila.Scan(
		&solicitud.ID,
		&solicitud.UsuarioID,
		&solicitud.SolicitadoEn,
		&solicitud.LimiteEn,
		&solicitud.Estado,
		&solicitud.EstadoAnterior,
		&solicitud.DesistidoEn,
		&solicitud.EjecutadoEn,
		&solicitud.ConservacionExcepcional,
		&solicitud.UsuarioPendienteID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"leer solicitud: %w",
			clasificarError(err),
		)
	}

	return &solicitud, nil
}
