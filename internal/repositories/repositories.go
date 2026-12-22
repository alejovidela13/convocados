package repositories

import (
	"context"
	"database/sql"
	"errors"
)

// Repositories agrupa los repositorios que utilizan
// una misma conexion o transaccion.
type Repositories struct {
	db DBTX

	Usuarios  *UsuarioRepository
	Jugadores *JugadorRepository
}

// New crea un conjunto de repositorios utilizando
// un ejecutor SQL compartido.
func New(db DBTX) *Repositories {
	return &Repositories{
		db: db,

		Usuarios:  NewUsuarioRepository(db),
		Jugadores: NewJugadorRepository(db),
	}
}

// Store centraliza el acceso a los repositorios
// y la administracion de transacciones.
type Store struct {
	*Repositories

	transactions *TransactionManager
}

// NewStore inicializa la capa de persistencia
// utilizando el pool de conexiones de MySQL.
func NewStore(db *sql.DB) *Store {
	return &Store{
		Repositories: New(db),
		transactions: NewTransactionManager(db),
	}
}

// WithinTransaction ejecuta una operacion utilizando
// repositorios vinculados a una misma transaccion.
func (s *Store) WithinTransaction(
	ctx context.Context,
	options *sql.TxOptions,
	fn func(*Repositories) error,
) error {

	if fn == nil {
		return errors.New(
			"la operacion de repositorios no puede ser nil",
		)
	}

	return s.transactions.WithinTransaction(
		ctx,
		options,
		func(tx DBTX) error {
			return fn(New(tx))
		},
	)
}
