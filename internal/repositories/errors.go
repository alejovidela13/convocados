package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"
)

var (
	ErrNoEncontrado = errors.New(
		"registro no encontrado",
	)

	ErrDuplicado = errors.New(
		"registro duplicado",
	)

	ErrIntegridadReferencial = errors.New(
		"violacion de integridad referencial",
	)

	ErrRestriccion = errors.New(
		"violacion de restriccion de datos",
	)

	ErrConflictoConcurrente = errors.New(
		"conflicto de concurrencia",
	)
)

// clasificarError convierte errores de SQL y MySQL
// en errores reconocibles por la capa de servicios.
//
// Conserva tambien el error original para permitir
// su inspeccion mediante errors.Is y errors.As.
func clasificarError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf(
			"%w: %w",
			ErrNoEncontrado,
			err,
		)
	}

	var mysqlErr *mysql.MySQLError

	if errors.As(err, &mysqlErr) {
		switch mysqlErr.Number {

		case 1062:
			return fmt.Errorf(
				"%w: %w",
				ErrDuplicado,
				err,
			)

		case 1216, 1217, 1451, 1452:
			return fmt.Errorf(
				"%w: %w",
				ErrIntegridadReferencial,
				err,
			)

		case 1048, 3819:
			return fmt.Errorf(
				"%w: %w",
				ErrRestriccion,
				err,
			)

		case 1205, 1213:
			return fmt.Errorf(
				"%w: %w",
				ErrConflictoConcurrente,
				err,
			)
		}
	}

	return err
}
