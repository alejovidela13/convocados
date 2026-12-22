package repositories

import (
	"context"
	"database/sql"
)

// DBTX define las operaciones SQL comunes a un pool
// de conexiones y a una transaccion.
type DBTX interface {
	ExecContext(
		ctx context.Context,
		query string,
		args ...any,
	) (sql.Result, error)

	QueryContext(
		ctx context.Context,
		query string,
		args ...any,
	) (*sql.Rows, error)

	QueryRowContext(
		ctx context.Context,
		query string,
		args ...any,
	) *sql.Row
}

// Verificaciones de compatibilidad en tiempo de compilacion.
var (
	_ DBTX = (*sql.DB)(nil)
	_ DBTX = (*sql.Tx)(nil)
)
