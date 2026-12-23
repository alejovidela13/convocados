package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/alejovidela13/convocados/internal/models"
)

type AcreditacionIdentidadRepository struct {
	db DBTX
}

func NewAcreditacionIdentidadRepository(db DBTX) *AcreditacionIdentidadRepository {
	return &AcreditacionIdentidadRepository{db: db}
}

const columnasAcreditacionIdentidad = `
	id,
	usuario_id,
	jugador_id,
	finalidad,
	iniciado_en,
	estado,
	metodo,
	resuelto_en,
	resultado,
	evidencia_minima
`

type CrearAcreditacionIdentidadParams struct {
	UsuarioID  uint64
	JugadorID  uint64
	Finalidad  string
	IniciadoEn time.Time
	Estado     string
	Metodo     *string
}

func (r *AcreditacionIdentidadRepository) Crear(
	ctx context.Context,
	params CrearAcreditacionIdentidadParams,
) (uint64, error) {

	if _, ok := r.db.(*sql.Tx); !ok {
		return 0, fmt.Errorf(
			"crear acreditacion requiere una transaccion",
		)
	}

	const consulta = `
		INSERT INTO acreditaciones_identidad (
			usuario_id,
			jugador_id,
			finalidad,
			iniciado_en,
			estado,
			metodo
		)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		params.UsuarioID,
		params.JugadorID,
		params.Finalidad,
		params.IniciadoEn.UTC(),
		params.Estado,
		params.Metodo,
	)

	if err != nil {
		return 0, fmt.Errorf(
			"crear acreditacion: %w",
			clasificarError(err),
		)
	}

	return obtenerIDInsertado(resultado)
}

func (r *AcreditacionIdentidadRepository) ObtenerPorID(
	ctx context.Context,
	id uint64,
) (*models.AcreditacionIdentidad, error) {

	consulta := `
		SELECT ` + columnasAcreditacionIdentidad + `
		FROM acreditaciones_identidad
		WHERE id = ?
	`

	return leerAcreditacionIdentidad(
		r.db.QueryRowContext(ctx, consulta, id),
	)
}

func (r *AcreditacionIdentidadRepository) ObtenerPorIDParaActualizar(
	ctx context.Context,
	id uint64,
) (*models.AcreditacionIdentidad, error) {

	if _, ok := r.db.(*sql.Tx); !ok {
		return nil, fmt.Errorf(
			"bloquear acreditacion requiere una transaccion",
		)
	}

	consulta := `
		SELECT ` + columnasAcreditacionIdentidad + `
		FROM acreditaciones_identidad
		WHERE id = ?
		FOR UPDATE
	`

	return leerAcreditacionIdentidad(
		r.db.QueryRowContext(ctx, consulta, id),
	)
}

func (r *AcreditacionIdentidadRepository) ListarPorUsuario(
	ctx context.Context,
	usuarioID uint64,
) ([]models.AcreditacionIdentidad, error) {

	consulta := `
		SELECT ` + columnasAcreditacionIdentidad + `
		FROM acreditaciones_identidad
		WHERE usuario_id = ?
		ORDER BY iniciado_en DESC, id DESC
	`

	filas, err := r.db.QueryContext(
		ctx, consulta, usuarioID,
	)
	if err != nil {
		return nil, clasificarError(err)
	}
	defer filas.Close()

	acreditaciones := make([]models.AcreditacionIdentidad, 0)

	for filas.Next() {
		acreditacion, err := leerAcreditacionIdentidad(filas)
		if err != nil {
			return nil, err
		}

		acreditaciones = append(acreditaciones, *acreditacion)
	}

	if err := filas.Err(); err != nil {
		return nil, clasificarError(err)
	}

	return acreditaciones, nil
}

type ResolverAcreditacionIdentidadParams struct {
	ID              uint64
	EstadoEsperado  string
	EstadoFinal     string
	Metodo          string
	Resultado       string
	ResueltoEn      time.Time
	EvidenciaMinima json.RawMessage
}

// Resolver registra el resultado de una acreditacion.
// No vincula automaticamente al jugador con la cuenta.
func (r *AcreditacionIdentidadRepository) Resolver(
	ctx context.Context,
	params ResolverAcreditacionIdentidadParams,
) error {

	if _, ok := r.db.(*sql.Tx); !ok {
		return fmt.Errorf(
			"resolver acreditacion requiere una transaccion",
		)
	}

	if params.EstadoFinal == "" ||
		params.EstadoFinal == params.EstadoEsperado ||
		params.Metodo == "" ||
		params.Resultado == "" {
		return ErrRestriccion
	}

	var evidencia any

	if len(params.EvidenciaMinima) > 0 {
		if !json.Valid(params.EvidenciaMinima) {
			return ErrRestriccion
		}

		evidencia = string(params.EvidenciaMinima)
	}

	const consulta = `
		UPDATE acreditaciones_identidad
		SET estado = ?,
			metodo = ?,
			resultado = ?,
			resuelto_en = ?,
			evidencia_minima = ?
		WHERE id = ?
		AND estado = ?
		AND resuelto_en IS NULL
		AND iniciado_en <= ?
	`

	fecha := params.ResueltoEn.UTC()

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		params.EstadoFinal,
		params.Metodo,
		params.Resultado,
		fecha,
		evidencia,
		params.ID,
		params.EstadoEsperado,
		fecha,
	)

	if err != nil {
		return fmt.Errorf(
			"resolver acreditacion: %w",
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

func leerAcreditacionIdentidad(
	fila scanner,
) (*models.AcreditacionIdentidad, error) {

	var acreditacion models.AcreditacionIdentidad
	var evidencia []byte

	err := fila.Scan(
		&acreditacion.ID,
		&acreditacion.UsuarioID,
		&acreditacion.JugadorID,
		&acreditacion.Finalidad,
		&acreditacion.IniciadoEn,
		&acreditacion.Estado,
		&acreditacion.Metodo,
		&acreditacion.ResueltoEn,
		&acreditacion.Resultado,
		&evidencia,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"leer acreditacion: %w",
			clasificarError(err),
		)
	}

	if len(evidencia) > 0 {
		if !json.Valid(evidencia) {
			return nil, ErrRestriccion
		}

		acreditacion.EvidenciaMinima =
			append(json.RawMessage(nil), evidencia...)
	}

	return &acreditacion, nil
}
