package repositories

import (
	"context"
	"database/sql"
	"errors"
)

type Repositories struct {
	db DBTX

	Usuarios                *UsuarioRepository
	Jugadores               *JugadorRepository
	MetodosAutenticacion    *MetodoAutenticacionRepository
	Sesiones                *SesionRepository
	TokensSeguridad         *TokenSeguridadRepository
	Roles                   *RolRepository
	AsignacionesRol         *AsignacionRolRepository
	AcreditacionesIdentidad *AcreditacionIdentidadRepository
	SolicitudesEliminacion  *SolicitudEliminacionRepository
}

func New(db DBTX) *Repositories {
	return &Repositories{
		db: db,

		Usuarios:                NewUsuarioRepository(db),
		Jugadores:               NewJugadorRepository(db),
		MetodosAutenticacion:    NewMetodoAutenticacionRepository(db),
		Sesiones:                NewSesionRepository(db),
		TokensSeguridad:         NewTokenSeguridadRepository(db),
		Roles:                   NewRolRepository(db),
		AsignacionesRol:         NewAsignacionRolRepository(db),
		AcreditacionesIdentidad: NewAcreditacionIdentidadRepository(db),
		SolicitudesEliminacion:  NewSolicitudEliminacionRepository(db),
	}
}

type Store struct {
	*Repositories
	transactions *TransactionManager
}

func NewStore(db *sql.DB) *Store {
	return &Store{
		Repositories: New(db),
		transactions: NewTransactionManager(db),
	}
}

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
