package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/alejovidela13/convocados/internal/models"
)

// SesionRepository administra la persistencia
// de las sesiones de autenticacion.
type SesionRepository struct {
	db DBTX
}

// NewSesionRepository crea un repositorio compatible
// con conexiones y transacciones.
func NewSesionRepository(db DBTX) *SesionRepository {
	return &SesionRepository{
		db: db,
	}
}

const columnasSesion = `
	id,
	usuario_id,
	hash_token,
	alcance,
	creado_en,
	vence_en,
	ultima_actividad_en,
	estado,
	revocado_en,
	motivo_revocacion,
	ultima_reautenticacion_en
`

// CrearSesionParams contiene los datos necesarios
// para registrar una nueva sesion.
type CrearSesionParams struct {
	UsuarioID               uint64
	HashToken               [32]byte
	Alcance                 string
	CreadoEn                time.Time
	VenceEn                 time.Time
	UltimaActividadEn       *time.Time
	Estado                  string
	UltimaReautenticacionEn *time.Time
}

// Crear registra una nueva sesion.
//
// El token original nunca debe llegar al repositorio.
func (r *SesionRepository) Crear(
	ctx context.Context,
	params CrearSesionParams,
) (uint64, error) {

	if params.HashToken == ([32]byte{}) {
		return 0, fmt.Errorf(
			"el hash de sesion no puede estar vacio: %w",
			ErrRestriccion,
		)
	}

	if !params.VenceEn.After(params.CreadoEn) {
		return 0, fmt.Errorf(
			"el vencimiento debe ser posterior a la creacion: %w",
			ErrRestriccion,
		)
	}

	var ultimaActividad *time.Time

	if params.UltimaActividadEn != nil {
		fecha := params.UltimaActividadEn.UTC()
		ultimaActividad = &fecha
	}

	var ultimaReautenticacion *time.Time

	if params.UltimaReautenticacionEn != nil {
		fecha := params.UltimaReautenticacionEn.UTC()
		ultimaReautenticacion = &fecha
	}

	const consulta = `
		INSERT INTO sesiones (
			usuario_id,
			hash_token,
			alcance,
			creado_en,
			vence_en,
			ultima_actividad_en,
			estado,
			ultima_reautenticacion_en
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		params.UsuarioID,
		params.HashToken[:],
		params.Alcance,
		params.CreadoEn.UTC(),
		params.VenceEn.UTC(),
		ultimaActividad,
		params.Estado,
		ultimaReautenticacion,
	)

	if err != nil {
		return 0, fmt.Errorf(
			"crear sesion: %w",
			clasificarError(err),
		)
	}

	return obtenerIDInsertado(resultado)
}

// ObtenerPorID recupera una sesion por su ID.
func (r *SesionRepository) ObtenerPorID(
	ctx context.Context,
	id uint64,
) (*models.Sesion, error) {

	consulta := `
		SELECT ` + columnasSesion + `
		FROM sesiones
		WHERE id = ?
	`

	return leerSesion(
		r.db.QueryRowContext(ctx, consulta, id),
	)
}

// ObtenerPorHashToken recupera una sesion
// mediante el hash de su token.
//
// La capa de servicios debe comprobar su estado,
// vencimiento, alcance y condiciones de seguridad.
func (r *SesionRepository) ObtenerPorHashToken(
	ctx context.Context,
	hash [32]byte,
) (*models.Sesion, error) {

	consulta := `
		SELECT ` + columnasSesion + `
		FROM sesiones
		WHERE hash_token = ?
	`

	return leerSesion(
		r.db.QueryRowContext(
			ctx,
			consulta,
			hash[:],
		),
	)
}

// ListarVigentesPorUsuario recupera las sesiones
// no revocadas y no vencidas de un usuario.
//
// El estado permitido se recibe desde el servicio.
func (r *SesionRepository) ListarVigentesPorUsuario(
	ctx context.Context,
	usuarioID uint64,
	estado string,
	ahora time.Time,
) ([]models.Sesion, error) {

	consulta := `
		SELECT ` + columnasSesion + `
		FROM sesiones
		WHERE usuario_id = ?
		AND estado = ?
		AND revocado_en IS NULL
		AND vence_en > ?
		ORDER BY creado_en DESC, id DESC
	`

	filas, err := r.db.QueryContext(
		ctx,
		consulta,
		usuarioID,
		estado,
		ahora.UTC(),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"listar sesiones vigentes: %w",
			clasificarError(err),
		)
	}
	defer filas.Close()

	sesiones := make([]models.Sesion, 0)

	for filas.Next() {
		sesion, err := leerSesion(filas)
		if err != nil {
			return nil, err
		}

		sesiones = append(sesiones, *sesion)
	}

	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf(
			"recorrer sesiones vigentes: %w",
			clasificarError(err),
		)
	}

	return sesiones, nil
}

// leerSesion convierte una fila SQL en un modelo
// y comprueba la longitud del hash almacenado.
func leerSesion(fila scanner) (*models.Sesion, error) {
	var sesion models.Sesion
	var hash []byte

	err := fila.Scan(
		&sesion.ID,
		&sesion.UsuarioID,
		&hash,
		&sesion.Alcance,
		&sesion.CreadoEn,
		&sesion.VenceEn,
		&sesion.UltimaActividadEn,
		&sesion.Estado,
		&sesion.RevocadoEn,
		&sesion.MotivoRevocacion,
		&sesion.UltimaReautenticacionEn,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"leer sesion: %w",
			clasificarError(err),
		)
	}

	sesion.HashToken, err = convertirHash32(hash)

	if err != nil {
		return nil, fmt.Errorf(
			"convertir hash de sesion: %w",
			err,
		)
	}

	return &sesion, nil
}
