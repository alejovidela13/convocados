package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/alejovidela13/convocados/internal/models"
)

// MetodoAutenticacionRepository administra la
// persistencia de los metodos de autenticacion.
type MetodoAutenticacionRepository struct {
	db DBTX
}

// NewMetodoAutenticacionRepository crea un repositorio
// compatible con conexiones y transacciones.
func NewMetodoAutenticacionRepository(
	db DBTX,
) *MetodoAutenticacionRepository {

	return &MetodoAutenticacionRepository{
		db: db,
	}
}

const columnasMetodoAutenticacion = `
	id,
	usuario_id,
	tipo,
	estado,
	hash_contrasena,
	identificador_proveedor,
	proveedor,
	vinculado_en,
	ultimo_uso_en
`

// CrearMetodoAutenticacionParams contiene los datos
// necesarios para registrar un metodo de acceso.
type CrearMetodoAutenticacionParams struct {
	UsuarioID              uint64
	Tipo                   string
	Estado                 string
	HashContrasena         *string
	IdentificadorProveedor *string
	Proveedor              *string
	VinculadoEn            time.Time
}

// Crear registra un metodo de autenticacion.
func (r *MetodoAutenticacionRepository) Crear(
	ctx context.Context,
	params CrearMetodoAutenticacionParams,
) (uint64, error) {

	const consulta = `
		INSERT INTO metodos_autenticacion (
			usuario_id,
			tipo,
			estado,
			hash_contrasena,
			identificador_proveedor,
			proveedor,
			vinculado_en
		)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		params.UsuarioID,
		params.Tipo,
		params.Estado,
		params.HashContrasena,
		params.IdentificadorProveedor,
		params.Proveedor,
		params.VinculadoEn.UTC(),
	)

	if err != nil {
		return 0, fmt.Errorf(
			"crear metodo de autenticacion: %w",
			clasificarError(err),
		)
	}

	return obtenerIDInsertado(resultado)
}

// ObtenerPorID recupera un metodo por su identificador.
func (r *MetodoAutenticacionRepository) ObtenerPorID(
	ctx context.Context,
	id uint64,
) (*models.MetodoAutenticacion, error) {

	consulta := `
		SELECT ` + columnasMetodoAutenticacion + `
		FROM metodos_autenticacion
		WHERE id = ?
	`

	return leerMetodoAutenticacion(
		r.db.QueryRowContext(ctx, consulta, id),
	)
}

// ObtenerPorProveedor recupera un metodo externo
// mediante su proveedor e identificador de identidad.
func (r *MetodoAutenticacionRepository) ObtenerPorProveedor(
	ctx context.Context,
	proveedor string,
	identificador string,
) (*models.MetodoAutenticacion, error) {

	consulta := `
		SELECT ` + columnasMetodoAutenticacion + `
		FROM metodos_autenticacion
		WHERE proveedor = ?
		AND identificador_proveedor = ?
		AND BINARY identificador_proveedor = BINARY ?
	`

	return leerMetodoAutenticacion(
		r.db.QueryRowContext(
			ctx,
			consulta,
			proveedor,
			identificador,
			identificador,
		),
	)
}

// ListarPorUsuario recupera todos los metodos
// asociados a una cuenta.
func (r *MetodoAutenticacionRepository) ListarPorUsuario(
	ctx context.Context,
	usuarioID uint64,
) ([]models.MetodoAutenticacion, error) {

	consulta := `
		SELECT ` + columnasMetodoAutenticacion + `
		FROM metodos_autenticacion
		WHERE usuario_id = ?
		ORDER BY id ASC
	`

	filas, err := r.db.QueryContext(
		ctx,
		consulta,
		usuarioID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"listar metodos de autenticacion: %w",
			clasificarError(err),
		)
	}
	defer filas.Close()

	metodos := make([]models.MetodoAutenticacion, 0)

	for filas.Next() {
		metodo, err := leerMetodoAutenticacion(filas)
		if err != nil {
			return nil, err
		}

		metodos = append(metodos, *metodo)
	}

	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf(
			"recorrer metodos de autenticacion: %w",
			clasificarError(err),
		)
	}

	return metodos, nil
}

// leerMetodoAutenticacion convierte una fila SQL
// en un modelo de autenticacion.
func leerMetodoAutenticacion(
	fila scanner,
) (*models.MetodoAutenticacion, error) {

	var metodo models.MetodoAutenticacion

	err := fila.Scan(
		&metodo.ID,
		&metodo.UsuarioID,
		&metodo.Tipo,
		&metodo.Estado,
		&metodo.HashContrasena,
		&metodo.IdentificadorProveedor,
		&metodo.Proveedor,
		&metodo.VinculadoEn,
		&metodo.UltimoUsoEn,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"leer metodo de autenticacion: %w",
			clasificarError(err),
		)
	}

	return &metodo, nil
}
