package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/alejovidela13/convocados/internal/models"
)

// JugadorRepository administra la persistencia
// de los registros de la tabla jugadores.
type JugadorRepository struct {
	db DBTX
}

// NewJugadorRepository crea un repositorio de jugadores.
func NewJugadorRepository(db DBTX) *JugadorRepository {
	return &JugadorRepository{
		db: db,
	}
}

// columnasJugador establece el orden de las columnas
// utilizadas en las consultas de lectura.
const columnasJugador = `
	id,
	usuario_id,
	localidad_id,
	nombre_completo,
	telefono_normalizado,
	fecha_nacimiento,
	estado_identidad,
	mayoria_edad_declarada,
	telefono_verificado_en,
	creado_en,
	anonimizado_en
`

// CrearJugadorParams contiene los datos necesarios
// para crear un jugador registrado o invitado.
type CrearJugadorParams struct {
	UsuarioID            *uint64
	LocalidadID          *uint64
	NombreCompleto       string
	TelefonoNormalizado  string
	FechaNacimiento      *time.Time
	EstadoIdentidad      string
	MayoriaEdadDeclarada bool
	TelefonoVerificadoEn *time.Time
	CreadoEn             time.Time
}

// Crear inserta un jugador y devuelve el identificador
// generado automaticamente por MySQL.
func (r *JugadorRepository) Crear(
	ctx context.Context,
	params CrearJugadorParams,
) (uint64, error) {

	const consulta = `
		INSERT INTO jugadores (
			usuario_id,
			localidad_id,
			nombre_completo,
			telefono_normalizado,
			fecha_nacimiento,
			estado_identidad,
			mayoria_edad_declarada,
			telefono_verificado_en,
			creado_en
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	var fechaNacimiento *string

	if params.FechaNacimiento != nil {
		fecha := params.FechaNacimiento.Format("2006-01-02")
		fechaNacimiento = &fecha
	}

	var telefonoVerificadoEn *time.Time

	if params.TelefonoVerificadoEn != nil {
		fecha := params.TelefonoVerificadoEn.UTC()
		telefonoVerificadoEn = &fecha
	}

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		params.UsuarioID,
		params.LocalidadID,
		params.NombreCompleto,
		params.TelefonoNormalizado,
		fechaNacimiento,
		params.EstadoIdentidad,
		params.MayoriaEdadDeclarada,
		telefonoVerificadoEn,
		params.CreadoEn.UTC(),
	)

	if err != nil {
		return 0, fmt.Errorf(
			"crear jugador: %w",
			clasificarError(err),
		)
	}

	return obtenerIDInsertado(resultado)
}

// ObtenerPorID recupera un jugador mediante
// su identificador unico.
func (r *JugadorRepository) ObtenerPorID(
	ctx context.Context,
	id uint64,
) (*models.Jugador, error) {

	const consulta = `
		SELECT ` + columnasJugador + `
		FROM jugadores
		WHERE id = ?
	`

	jugador, err := leerJugador(
		r.db.QueryRowContext(ctx, consulta, id),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"obtener jugador por ID: %w",
			err,
		)
	}

	return jugador, nil
}

// ObtenerPorUsuarioID recupera el jugador
// asociado a una cuenta de usuario.
func (r *JugadorRepository) ObtenerPorUsuarioID(
	ctx context.Context,
	usuarioID uint64,
) (*models.Jugador, error) {

	const consulta = `
		SELECT ` + columnasJugador + `
		FROM jugadores
		WHERE usuario_id = ?
	`

	jugador, err := leerJugador(
		r.db.QueryRowContext(ctx, consulta, usuarioID),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"obtener jugador por usuario: %w",
			err,
		)
	}

	return jugador, nil
}

// ObtenerPorTelefono recupera un jugador mediante
// su numero de telefono normalizado.
func (r *JugadorRepository) ObtenerPorTelefono(
	ctx context.Context,
	telefono string,
) (*models.Jugador, error) {

	const consulta = `
		SELECT ` + columnasJugador + `
		FROM jugadores
		WHERE telefono_normalizado = ?
	`

	jugador, err := leerJugador(
		r.db.QueryRowContext(ctx, consulta, telefono),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"obtener jugador por telefono: %w",
			err,
		)
	}

	return jugador, nil
}

// ExisteTelefono comprueba si un numero de telefono
// normalizado ya se encuentra registrado.
func (r *JugadorRepository) ExisteTelefono(
	ctx context.Context,
	telefono string,
) (bool, error) {

	const consulta = `
		SELECT EXISTS (
			SELECT 1
			FROM jugadores
			WHERE telefono_normalizado = ?
		)
	`

	var existe bool

	err := r.db.QueryRowContext(
		ctx,
		consulta,
		telefono,
	).Scan(&existe)

	if err != nil {
		return false, fmt.Errorf(
			"comprobar existencia de telefono: %w",
			clasificarError(err),
		)
	}

	return existe, nil
}

// leerJugador convierte un registro SQL
// en un modelo Jugador.
func leerJugador(fila scanner) (*models.Jugador, error) {
	var jugador models.Jugador

	err := fila.Scan(
		&jugador.ID,
		&jugador.UsuarioID,
		&jugador.LocalidadID,
		&jugador.NombreCompleto,
		&jugador.TelefonoNormalizado,
		&jugador.FechaNacimiento,
		&jugador.EstadoIdentidad,
		&jugador.MayoriaEdadDeclarada,
		&jugador.TelefonoVerificadoEn,
		&jugador.CreadoEn,
		&jugador.AnonimizadoEn,
	)

	if err != nil {
		return nil, clasificarError(err)
	}

	return &jugador, nil
}
