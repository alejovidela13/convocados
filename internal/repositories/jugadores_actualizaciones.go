package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/alejovidela13/convocados/internal/models"
)

// ObtenerPorIDParaActualizar recupera y bloquea
// un jugador dentro de una transaccion activa.
func (r *JugadorRepository) ObtenerPorIDParaActualizar(
	ctx context.Context,
	id uint64,
) (*models.Jugador, error) {

	if _, ok := r.db.(*sql.Tx); !ok {
		return nil, fmt.Errorf(
			"bloquear jugador: se requiere una transaccion activa",
		)
	}

	const consulta = `
		SELECT ` + columnasJugador + `
		FROM jugadores
		WHERE id = ?
		FOR UPDATE
	`

	jugador, err := leerJugador(
		r.db.QueryRowContext(ctx, consulta, id),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"obtener jugador para actualizar: %w",
			err,
		)
	}

	return jugador, nil
}

// ActualizarDatosPersonalesParams contiene los datos
// personales modificables del jugador.
type ActualizarDatosPersonalesParams struct {
	NombreCompleto       string
	LocalidadID          *uint64
	FechaNacimiento      *time.Time
	MayoriaEdadDeclarada bool
}

// ActualizarDatosPersonales modifica los datos
// personales sin alterar la identidad vinculada.
func (r *JugadorRepository) ActualizarDatosPersonales(
	ctx context.Context,
	id uint64,
	params ActualizarDatosPersonalesParams,
) error {

	const consulta = `
		UPDATE jugadores
		SET
			nombre_completo = ?,
			localidad_id = ?,
			fecha_nacimiento = ?,
			mayoria_edad_declarada = ?
		WHERE id = ?
	`

	var fechaNacimiento *string

	if params.FechaNacimiento != nil {
		fecha := params.FechaNacimiento.Format("2006-01-02")
		fechaNacimiento = &fecha
	}

	return r.ejecutarActualizacion(
		ctx,
		"actualizar datos personales",
		consulta,
		id,
		params.NombreCompleto,
		params.LocalidadID,
		fechaNacimiento,
		params.MayoriaEdadDeclarada,
		id,
	)
}

// ActualizarTelefono modifica el telefono e invalida
// su verificacion cuando cambia el numero.
func (r *JugadorRepository) ActualizarTelefono(
	ctx context.Context,
	id uint64,
	telefono string,
) error {

	const consulta = `
		UPDATE jugadores
		SET
			telefono_verificado_en = CASE
				WHEN telefono_normalizado <=> ?
				THEN telefono_verificado_en
				ELSE NULL
			END,
			telefono_normalizado = ?
		WHERE id = ?
	`

	return r.ejecutarActualizacion(
		ctx,
		"actualizar telefono",
		consulta,
		id,
		telefono,
		telefono,
		id,
	)
}

// MarcarTelefonoVerificado registra la verificacion
// solamente si el telefono esperado sigue vigente.
func (r *JugadorRepository) MarcarTelefonoVerificado(
	ctx context.Context,
	id uint64,
	telefonoEsperado string,
	fecha time.Time,
) error {

	const consulta = `
		UPDATE jugadores
		SET telefono_verificado_en = ?
		WHERE id = ?
			AND BINARY telefono_normalizado = BINARY ?
			AND telefono_verificado_en IS NULL
			AND anonimizado_en IS NULL
	`

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		fecha.UTC(),
		id,
		telefonoEsperado,
	)

	if err != nil {
		return fmt.Errorf(
			"verificar telefono: %w",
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
			"verificar telefono: %w",
			ErrConflictoConcurrente,
		)
	}

	return nil
}

// ActualizarEstadoIdentidad modifica el estado
// de identidad del jugador.
func (r *JugadorRepository) ActualizarEstadoIdentidad(
	ctx context.Context,
	id uint64,
	estado string,
) error {

	const consulta = `
		UPDATE jugadores
		SET estado_identidad = ?
		WHERE id = ?
	`

	return r.ejecutarActualizacion(
		ctx,
		"actualizar estado de identidad",
		consulta,
		id,
		estado,
		id,
	)
}

// VincularUsuario asocia un jugador sin cuenta
// a un usuario existente.
//
// La acreditacion de identidad debe haber sido
// comprobada previamente por el servicio.
func (r *JugadorRepository) VincularUsuario(
	ctx context.Context,
	jugadorID uint64,
	usuarioID uint64,
	estadoIdentidad string,
) error {

	if _, ok := r.db.(*sql.Tx); !ok {
		return fmt.Errorf(
			"vincular usuario: se requiere una transaccion activa",
		)
	}

	const consulta = `
		UPDATE jugadores
		SET
			usuario_id = ?,
			estado_identidad = ?
		WHERE id = ?
			AND usuario_id IS NULL
			AND anonimizado_en IS NULL
	`

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		usuarioID,
		estadoIdentidad,
		jugadorID,
	)

	if err != nil {
		return fmt.Errorf(
			"vincular usuario con jugador: %w",
			clasificarError(err),
		)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"comprobar vinculacion: %w",
			clasificarError(err),
		)
	}

	if filas != 1 {
		return fmt.Errorf(
			"vincular usuario con jugador: %w",
			ErrConflictoConcurrente,
		)
	}

	return nil
}

// ejecutarActualizacion centraliza la ejecucion
// y comprobacion de actualizaciones de jugadores.
func (r *JugadorRepository) ejecutarActualizacion(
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
