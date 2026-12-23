package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/alejovidela13/convocados/internal/models"
)

// ObtenerPorIDParaActualizar recupera y bloquea
// un metodo de autenticacion dentro de una transaccion.
func (r *MetodoAutenticacionRepository) ObtenerPorIDParaActualizar(
	ctx context.Context,
	id uint64,
) (*models.MetodoAutenticacion, error) {

	if _, ok := r.db.(*sql.Tx); !ok {
		return nil, fmt.Errorf(
			"el bloqueo del metodo de autenticacion requiere una transaccion",
		)
	}

	consulta := `
		SELECT ` + columnasMetodoAutenticacion + `
		FROM metodos_autenticacion
		WHERE id = ?
		FOR UPDATE
	`

	return leerMetodoAutenticacion(
		r.db.QueryRowContext(ctx, consulta, id),
	)
}

// ActualizarHashContrasena reemplaza el hash
// de una contrasena existente.
//
// La generacion y validacion del hash corresponde
// a la capa de seguridad.
func (r *MetodoAutenticacionRepository) ActualizarHashContrasena(
	ctx context.Context,
	id uint64,
	hash string,
) error {

	if _, ok := r.db.(*sql.Tx); !ok {
		return fmt.Errorf(
			"actualizar la contrasena requiere una transaccion",
		)
	}

	if hash == "" {
		return fmt.Errorf(
			"el hash de contrasena no puede estar vacio",
		)
	}

	const consulta = `
		UPDATE metodos_autenticacion
		SET hash_contrasena = ?
		WHERE id = ?
		AND hash_contrasena IS NOT NULL
	`

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		hash,
		id,
	)

	if err != nil {
		return fmt.Errorf(
			"actualizar hash de contrasena: %w",
			clasificarError(err),
		)
	}

	cantidad, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"comprobar actualizacion de contrasena: %w",
			clasificarError(err),
		)
	}

	if cantidad == 0 {
		metodo, err := r.ObtenerPorIDParaActualizar(ctx, id)
		if err != nil {
			return err
		}

		if !metodo.TieneContrasena() {
			return fmt.Errorf(
				"el metodo no contiene una contrasena: %w",
				ErrRestriccion,
			)
		}

		if *metodo.HashContrasena != hash {
			return fmt.Errorf(
				"no se pudo actualizar la contrasena: %w",
				ErrConflictoConcurrente,
			)
		}
	}

	if cantidad > 1 {
		return fmt.Errorf(
			"se actualizaron multiples metodos de autenticacion",
		)
	}

	return nil
}

// ActualizarEstado modifica el estado de un
// metodo de autenticacion.
//
// Las transiciones permitidas se validan
// en la capa de servicios.
func (r *MetodoAutenticacionRepository) ActualizarEstado(
	ctx context.Context,
	id uint64,
	estado string,
) error {

	if _, ok := r.db.(*sql.Tx); !ok {
		return fmt.Errorf(
			"actualizar el estado del metodo requiere una transaccion",
		)
	}

	const consulta = `
		UPDATE metodos_autenticacion
		SET estado = ?
		WHERE id = ?
	`

	return r.ejecutarActualizacion(
		ctx,
		"actualizar estado del metodo",
		consulta,
		id,
		estado,
		id,
	)
}

// RegistrarUltimoUso actualiza la fecha del
// ultimo uso sin permitir retrocesos temporales.
func (r *MetodoAutenticacionRepository) RegistrarUltimoUso(
	ctx context.Context,
	id uint64,
	fecha time.Time,
) error {

	const consulta = `
		UPDATE metodos_autenticacion
		SET ultimo_uso_en = CASE
			WHEN ultimo_uso_en IS NULL
				OR ultimo_uso_en < ?
			THEN ?
			ELSE ultimo_uso_en
		END
		WHERE id = ?
	`

	fechaUTC := fecha.UTC()

	return r.ejecutarActualizacion(
		ctx,
		"registrar ultimo uso del metodo",
		consulta,
		id,
		fechaUTC,
		fechaUTC,
		id,
	)
}

// ejecutarActualizacion centraliza el tratamiento
// de resultados de las operaciones UPDATE.
func (r *MetodoAutenticacionRepository) ejecutarActualizacion(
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

	cantidad, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"%s: comprobar filas afectadas: %w",
			operacion,
			clasificarError(err),
		)
	}

	if cantidad == 0 {
		_, err := r.ObtenerPorID(ctx, id)
		if err != nil {
			return fmt.Errorf(
				"%s: %w",
				operacion,
				err,
			)
		}

		return nil
	}

	if cantidad > 1 {
		return fmt.Errorf(
			"%s: se modificaron multiples registros",
			operacion,
		)
	}

	return nil
}
