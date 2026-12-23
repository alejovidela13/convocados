package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/alejovidela13/convocados/internal/models"
)

// ObtenerPorIDParaActualizar bloquea una sesion
// dentro de una transaccion.
func (r *SesionRepository) ObtenerPorIDParaActualizar(
	ctx context.Context,
	id uint64,
) (*models.Sesion, error) {

	if _, ok := r.db.(*sql.Tx); !ok {
		return nil, fmt.Errorf(
			"el bloqueo de sesion requiere una transaccion",
		)
	}

	consulta := `
		SELECT ` + columnasSesion + `
		FROM sesiones
		WHERE id = ?
		FOR UPDATE
	`

	return leerSesion(
		r.db.QueryRowContext(ctx, consulta, id),
	)
}

// RegistrarActividad actualiza la ultima actividad
// de una sesion vigente sin extender su vencimiento.
func (r *SesionRepository) RegistrarActividad(
	ctx context.Context,
	id uint64,
	estadoVigente string,
	fecha time.Time,
) error {

	const consulta = `
		UPDATE sesiones
		SET ultima_actividad_en = CASE
			WHEN ultima_actividad_en IS NULL
				OR ultima_actividad_en < ?
			THEN ?
			ELSE ultima_actividad_en
		END
		WHERE id = ?
		AND estado = ?
		AND revocado_en IS NULL
		AND creado_en <= ?
		AND vence_en > ?
	`

	fecha = fecha.UTC()

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		fecha,
		fecha,
		id,
		estadoVigente,
		fecha,
		fecha,
	)

	if err != nil {
		return fmt.Errorf(
			"registrar actividad: %w",
			clasificarError(err),
		)
	}

	cantidad, err := resultado.RowsAffected()
	if err != nil {
		return clasificarError(err)
	}

	if cantidad == 0 {
		sesion, err := r.ObtenerPorID(ctx, id)
		if err != nil {
			return err
		}

		if sesion.Estado != estadoVigente ||
			sesion.EstaRevocada() ||
			sesion.EstaVencida(fecha) ||
			fecha.Before(sesion.CreadoEn) ||
			sesion.UltimaActividadEn == nil ||
			sesion.UltimaActividadEn.Before(fecha) {

			return ErrConflictoConcurrente
		}
	}

	if cantidad > 1 {
		return ErrRestriccion
	}

	return nil
}

// RegistrarReautenticacion registra una nueva
// comprobacion de identidad.
func (r *SesionRepository) RegistrarReautenticacion(
	ctx context.Context,
	id uint64,
	estadoVigente string,
	fecha time.Time,
) error {

	if _, ok := r.db.(*sql.Tx); !ok {
		return fmt.Errorf(
			"registrar reautenticacion requiere una transaccion",
		)
	}

	sesion, err := r.ObtenerPorIDParaActualizar(ctx, id)
	if err != nil {
		return err
	}

	fecha = fecha.UTC()

	if sesion.Estado != estadoVigente ||
		sesion.EstaRevocada() ||
		sesion.EstaVencida(fecha) ||
		fecha.Before(sesion.CreadoEn) {

		return ErrConflictoConcurrente
	}

	if sesion.UltimaReautenticacionEn != nil &&
		!fecha.After(*sesion.UltimaReautenticacionEn) {

		return nil
	}

	const consulta = `
		UPDATE sesiones
		SET ultima_reautenticacion_en = ?
		WHERE id = ?
	`

	_, err = r.db.ExecContext(
		ctx,
		consulta,
		fecha,
		id,
	)

	if err != nil {
		return fmt.Errorf(
			"registrar reautenticacion: %w",
			clasificarError(err),
		)
	}

	return nil
}

// Revocar invalida una sesion individual.
func (r *SesionRepository) Revocar(
	ctx context.Context,
	id uint64,
	estadoRevocado string,
	motivo string,
	fecha time.Time,
) error {

	if _, ok := r.db.(*sql.Tx); !ok {
		return fmt.Errorf(
			"revocar sesion requiere una transaccion",
		)
	}

	sesion, err := r.ObtenerPorIDParaActualizar(ctx, id)
	if err != nil {
		return err
	}

	// Una sesion revocada no debe modificarse nuevamente.
	if sesion.EstaRevocada() {
		return nil
	}

	fecha = fecha.UTC()

	if fecha.Before(sesion.CreadoEn) {
		return ErrRestriccion
	}

	const consulta = `
		UPDATE sesiones
		SET estado = ?,
			revocado_en = ?,
			motivo_revocacion = ?
		WHERE id = ?
		AND revocado_en IS NULL
	`

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		estadoRevocado,
		fecha,
		motivo,
		id,
	)

	if err != nil {
		return fmt.Errorf(
			"revocar sesion: %w",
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

// RevocarPorUsuario invalida las sesiones no revocadas
// de una cuenta.
//
// El servicio debe bloquear previamente al usuario
// para coordinar esta operacion con nuevos inicios
// de sesion.
func (r *SesionRepository) RevocarPorUsuario(
	ctx context.Context,
	usuarioID uint64,
	estadoRevocado string,
	motivo string,
	fecha time.Time,
) (int64, error) {

	if _, ok := r.db.(*sql.Tx); !ok {
		return 0, fmt.Errorf(
			"revocar sesiones requiere una transaccion",
		)
	}

	const consulta = `
		UPDATE sesiones
		SET estado = ?,
			revocado_en = ?,
			motivo_revocacion = ?
		WHERE usuario_id = ?
		AND revocado_en IS NULL
		AND creado_en <= ?
	`

	fecha = fecha.UTC()

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		estadoRevocado,
		fecha,
		motivo,
		usuarioID,
		fecha,
	)

	if err != nil {
		return 0, fmt.Errorf(
			"revocar sesiones del usuario: %w",
			clasificarError(err),
		)
	}

	cantidad, err := resultado.RowsAffected()
	if err != nil {
		return 0, clasificarError(err)
	}

	return cantidad, nil
}
