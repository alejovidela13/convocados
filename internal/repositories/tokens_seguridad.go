package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/alejovidela13/convocados/internal/models"
)

type TokenSeguridadRepository struct {
	db DBTX
}

func NewTokenSeguridadRepository(db DBTX) *TokenSeguridadRepository {
	return &TokenSeguridadRepository{db: db}
}

const columnasTokenSeguridad = `
	id,
	usuario_id,
	jugador_id,
	partido_id,
	hash_token,
	finalidad,
	emitido_en,
	vence_en,
	estado,
	usado_en,
	revocado_en,
	email_pendiente
`

type CrearTokenSeguridadParams struct {
	UsuarioID      *uint64
	JugadorID      *uint64
	PartidoID      *uint64
	HashToken      [32]byte
	Finalidad      string
	EmitidoEn      time.Time
	VenceEn        time.Time
	Estado         string
	EmailPendiente *string
}

// Crear almacena exclusivamente el hash del token.
func (r *TokenSeguridadRepository) Crear(
	ctx context.Context,
	params CrearTokenSeguridadParams,
) (uint64, error) {

	if params.HashToken == ([32]byte{}) {
		return 0, fmt.Errorf(
			"hash de token vacio: %w", ErrRestriccion,
		)
	}

	if !params.VenceEn.After(params.EmitidoEn) {
		return 0, fmt.Errorf(
			"vencimiento invalido: %w", ErrRestriccion,
		)
	}

	if params.UsuarioID == nil && params.JugadorID == nil {
		return 0, fmt.Errorf(
			"el token requiere un titular: %w", ErrRestriccion,
		)
	}

	const consulta = `
		INSERT INTO tokens_seguridad (
			usuario_id,
			jugador_id,
			partido_id,
			hash_token,
			finalidad,
			emitido_en,
			vence_en,
			estado,
			email_pendiente
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		params.UsuarioID,
		params.JugadorID,
		params.PartidoID,
		params.HashToken[:],
		params.Finalidad,
		params.EmitidoEn.UTC(),
		params.VenceEn.UTC(),
		params.Estado,
		params.EmailPendiente,
	)

	if err != nil {
		return 0, fmt.Errorf(
			"crear token de seguridad: %w",
			clasificarError(err),
		)
	}

	return obtenerIDInsertado(resultado)
}

func (r *TokenSeguridadRepository) ObtenerPorID(
	ctx context.Context,
	id uint64,
) (*models.TokenSeguridad, error) {

	consulta := `
		SELECT ` + columnasTokenSeguridad + `
		FROM tokens_seguridad
		WHERE id = ?
	`

	return leerTokenSeguridad(
		r.db.QueryRowContext(ctx, consulta, id),
	)
}

func (r *TokenSeguridadRepository) ObtenerPorHashToken(
	ctx context.Context,
	hash [32]byte,
) (*models.TokenSeguridad, error) {

	consulta := `
		SELECT ` + columnasTokenSeguridad + `
		FROM tokens_seguridad
		WHERE hash_token = ?
	`

	return leerTokenSeguridad(
		r.db.QueryRowContext(ctx, consulta, hash[:]),
	)
}

func (r *TokenSeguridadRepository) ObtenerPorIDParaActualizar(
	ctx context.Context,
	id uint64,
) (*models.TokenSeguridad, error) {

	if _, ok := r.db.(*sql.Tx); !ok {
		return nil, fmt.Errorf(
			"el bloqueo de token requiere una transaccion",
		)
	}

	consulta := `
		SELECT ` + columnasTokenSeguridad + `
		FROM tokens_seguridad
		WHERE id = ?
		FOR UPDATE
	`

	return leerTokenSeguridad(
		r.db.QueryRowContext(ctx, consulta, id),
	)
}

// Consumir invalida atomicamente un token de un solo uso.
// No debe utilizarse para credenciales reutilizables.
func (r *TokenSeguridadRepository) Consumir(
	ctx context.Context,
	id uint64,
	finalidad string,
	estadoVigente string,
	estadoUsado string,
	fecha time.Time,
) error {

	if _, ok := r.db.(*sql.Tx); !ok {
		return fmt.Errorf(
			"consumir token requiere una transaccion",
		)
	}

	if estadoVigente == estadoUsado {
		return ErrRestriccion
	}

	const consulta = `
		UPDATE tokens_seguridad
		SET estado = ?,
			usado_en = ?
		WHERE id = ?
		AND finalidad = ?
		AND estado = ?
		AND usado_en IS NULL
		AND revocado_en IS NULL
		AND emitido_en <= ?
		AND vence_en > ?
	`

	fecha = fecha.UTC()

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		estadoUsado,
		fecha,
		id,
		finalidad,
		estadoVigente,
		fecha,
		fecha,
	)

	if err != nil {
		return fmt.Errorf(
			"consumir token: %w", clasificarError(err),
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

// Revocar invalida un token que todavia no fue utilizado.
func (r *TokenSeguridadRepository) Revocar(
	ctx context.Context,
	id uint64,
	estadoRevocado string,
	fecha time.Time,
) error {

	if _, ok := r.db.(*sql.Tx); !ok {
		return fmt.Errorf(
			"revocar token requiere una transaccion",
		)
	}

	token, err := r.ObtenerPorIDParaActualizar(ctx, id)
	if err != nil {
		return err
	}

	if token.EstaRevocado() {
		return nil
	}

	if token.FueUtilizado() {
		return ErrConflictoConcurrente
	}

	fecha = fecha.UTC()

	if fecha.Before(token.EmitidoEn) {
		return ErrRestriccion
	}

	const consulta = `
		UPDATE tokens_seguridad
		SET estado = ?,
			revocado_en = ?
		WHERE id = ?
		AND usado_en IS NULL
		AND revocado_en IS NULL
	`

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		estadoRevocado,
		fecha,
		id,
	)

	if err != nil {
		return fmt.Errorf(
			"revocar token: %w", clasificarError(err),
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

// RevocarPorUsuarioYFinalidad invalida los tokens
// pendientes de una finalidad determinada.
//
// El servicio debe bloquear previamente al usuario.
func (r *TokenSeguridadRepository) RevocarPorUsuarioYFinalidad(
	ctx context.Context,
	usuarioID uint64,
	finalidad string,
	estadoRevocado string,
	fecha time.Time,
) (int64, error) {

	if _, ok := r.db.(*sql.Tx); !ok {
		return 0, fmt.Errorf(
			"revocar tokens requiere una transaccion",
		)
	}

	const consulta = `
		UPDATE tokens_seguridad
		SET estado = ?,
			revocado_en = ?
		WHERE usuario_id = ?
		AND finalidad = ?
		AND usado_en IS NULL
		AND revocado_en IS NULL
		AND emitido_en <= ?
	`

	fecha = fecha.UTC()

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		estadoRevocado,
		fecha,
		usuarioID,
		finalidad,
		fecha,
	)

	if err != nil {
		return 0, fmt.Errorf(
			"revocar tokens del usuario: %w",
			clasificarError(err),
		)
	}

	cantidad, err := resultado.RowsAffected()
	if err != nil {
		return 0, clasificarError(err)
	}

	return cantidad, nil
}

func leerTokenSeguridad(
	fila scanner,
) (*models.TokenSeguridad, error) {

	var token models.TokenSeguridad
	var hash []byte

	err := fila.Scan(
		&token.ID,
		&token.UsuarioID,
		&token.JugadorID,
		&token.PartidoID,
		&hash,
		&token.Finalidad,
		&token.EmitidoEn,
		&token.VenceEn,
		&token.Estado,
		&token.UsadoEn,
		&token.RevocadoEn,
		&token.EmailPendiente,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"leer token: %w", clasificarError(err),
		)
	}

	token.HashToken, err = convertirHash32(hash)
	if err != nil {
		return nil, fmt.Errorf(
			"convertir hash del token: %w", err,
		)
	}

	return &token, nil
}
