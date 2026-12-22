package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// TransactionManager administra la ejecucion
// de transacciones sobre la base de datos.
type TransactionManager struct {
	db *sql.DB
}

// NewTransactionManager crea un administrador
// de transacciones utilizando el pool existente.
func NewTransactionManager(db *sql.DB) *TransactionManager {
	return &TransactionManager{
		db: db,
	}
}

// WithinTransaction ejecuta una operacion dentro
// de una transaccion.
//
// Si la operacion finaliza correctamente, confirma
// los cambios mediante Commit.
//
// Si ocurre un error o un panic, intenta revertir
// los cambios mediante Rollback.
func (m *TransactionManager) WithinTransaction(
	ctx context.Context,
	options *sql.TxOptions,
	fn func(DBTX) error,
) (err error) {

	if fn == nil {
		return errors.New(
			"la operacion de la transaccion no puede ser nil",
		)
	}

	tx, err := m.db.BeginTx(ctx, options)
	if err != nil {
		return fmt.Errorf(
			"iniciar transaccion: %w",
			clasificarError(err),
		)
	}

	defer func() {
		rollbackErr := tx.Rollback()

		if rollbackErr != nil &&
			!errors.Is(rollbackErr, sql.ErrTxDone) {

			err = errors.Join(
				err,
				fmt.Errorf(
					"revertir transaccion: %w",
					clasificarError(rollbackErr),
				),
			)
		}
	}()

	if err = fn(tx); err != nil {
		return fmt.Errorf(
			"ejecutar transaccion: %w",
			clasificarError(err),
		)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf(
			"confirmar transaccion: %w",
			clasificarError(err),
		)
	}

	return nil
}
