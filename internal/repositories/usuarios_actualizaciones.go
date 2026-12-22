package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/alejovidela13/convocados/internal/models"
)

// ObtenerPorIDParaActualizar recupera y bloquea
// un usuario dentro de una transaccion activa.
func (r *UsuarioRepository) ObtenerPorIDParaActualizar(
	ctx context.Context,
	id uint64,
) (*models.Usuario, error) {

	if _, ok := r.db.(*sql.Tx); !ok {
		return nil, fmt.Errorf(
			"bloquear usuario: se requiere una transaccion activa",
		)
	}

	const consulta = `
		SELECT ` + columnasUsuario + `
		FROM usuarios
		WHERE id = ?
		FOR UPDATE
	`

	usuario, err := leerUsuario(
		r.db.QueryRowContext(ctx, consulta, id),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"obtener usuario para actualizar: %w",
			err,
		)
	}

	return usuario, nil
}

// ActualizarEmail modifica el correo electronico
// e invalida su verificacion anterior.
func (r *UsuarioRepository) ActualizarEmail(
	ctx context.Context,
	id uint64,
	email string,
) error {

	const consulta = `
		UPDATE usuarios
		SET
			email = ?,
			email_verificado_en = NULL
		WHERE id = ?
	`

	return r.ejecutarActualizacion(
		ctx,
		"actualizar email",
		consulta,
		id,
		email,
		id,
	)
}

// MarcarEmailVerificado registra la verificacion
// solamente si el correo esperado sigue vigente.
func (r *UsuarioRepository) MarcarEmailVerificado(
	ctx context.Context,
	id uint64,
	emailEsperado string,
	fecha time.Time,
) error {

	const consulta = `
		UPDATE usuarios
		SET email_verificado_en = ?
		WHERE id = ?
			AND BINARY email = BINARY ?
			AND email_verificado_en IS NULL
	`

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		fecha.UTC(),
		id,
		emailEsperado,
	)

	if err != nil {
		return fmt.Errorf(
			"verificar email: %w",
			clasificarError(err),
		)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"verificar filas afectadas: %w",
			clasificarError(err),
		)
	}

	if filas != 1 {
		return fmt.Errorf(
			"verificar email: %w",
			ErrConflictoConcurrente,
		)
	}

	return nil
}

// ActualizarEstado modifica el estado de una cuenta.
func (r *UsuarioRepository) ActualizarEstado(
	ctx context.Context,
	id uint64,
	estado string,
) error {

	const consulta = `
		UPDATE usuarios
		SET estado = ?
		WHERE id = ?
	`

	return r.ejecutarActualizacion(
		ctx,
		"actualizar estado",
		consulta,
		id,
		estado,
		id,
	)
}

// RegistrarUltimoAcceso actualiza la fecha del
// ultimo acceso sin reemplazar una fecha mas reciente.
func (r *UsuarioRepository) RegistrarUltimoAcceso(
	ctx context.Context,
	id uint64,
	fecha time.Time,
) error {

	const consulta = `
		UPDATE usuarios
		SET ultimo_acceso_en = CASE
			WHEN ultimo_acceso_en IS NULL
				OR ultimo_acceso_en < ?
			THEN ?
			ELSE ultimo_acceso_en
		END
		WHERE id = ?
	`

	return r.ejecutarActualizacion(
		ctx,
		"registrar ultimo acceso",
		consulta,
		id,
		fecha.UTC(),
		fecha.UTC(),
		id,
	)
}

// RegistrarDesactivacion modifica conjuntamente
// el estado y la fecha de desactivacion.
func (r *UsuarioRepository) RegistrarDesactivacion(
	ctx context.Context,
	id uint64,
	estado string,
	fecha time.Time,
) error {

	const consulta = `
		UPDATE usuarios
		SET
			estado = ?,
			desactivado_en = ?
		WHERE id = ?
	`

	return r.ejecutarActualizacion(
		ctx,
		"registrar desactivacion",
		consulta,
		id,
		estado,
		fecha.UTC(),
		id,
	)
}

// RegistrarReactivacion modifica el estado
// y elimina la fecha de desactivacion vigente.
func (r *UsuarioRepository) RegistrarReactivacion(
	ctx context.Context,
	id uint64,
	estado string,
) error {

	const consulta = `
		UPDATE usuarios
		SET
			estado = ?,
			desactivado_en = NULL
		WHERE id = ?
	`

	return r.ejecutarActualizacion(
		ctx,
		"registrar reactivacion",
		consulta,
		id,
		estado,
		id,
	)
}

// ejecutarActualizacion centraliza la ejecucion
// y comprobacion de actualizaciones de usuarios.
func (r *UsuarioRepository) ejecutarActualizacion(
	ctx context.Context,
	operacion string,
	consulta string,
	id uint64,
	args ...any,
) error {

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		args...,
	)

	if err != nil {
		return fmt.Errorf(
			"%s: %w",
			operacion,
			clasificarError(err),
		)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"%s: comprobar filas afectadas: %w",
			operacion,
			clasificarError(err),
		)
	}

	if filas == 0 {
		// MySQL puede devolver cero filas modificadas
		// aunque el registro exista y sus valores
		// ya coincidan con los solicitados.
		if _, err := r.ObtenerPorID(ctx, id); err != nil {
			return fmt.Errorf(
				"%s: %w",
				operacion,
				err,
			)
		}
	}

	if filas > 1 {
		return fmt.Errorf(
			"%s: cantidad inesperada de filas afectadas: %d",
			operacion,
			filas,
		)
	}

	return nil
}
