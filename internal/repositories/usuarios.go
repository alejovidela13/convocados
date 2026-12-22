package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/alejovidela13/convocados/internal/models"
)

// UsuarioRepository administra la persistencia
// de los registros de la tabla usuarios.
type UsuarioRepository struct {
	db DBTX
}

// NewUsuarioRepository crea un repositorio de usuarios.
func NewUsuarioRepository(db DBTX) *UsuarioRepository {
	return &UsuarioRepository{
		db: db,
	}
}

// columnasUsuario establece el orden de las columnas
// utilizadas en las consultas de lectura.
const columnasUsuario = `
	id,
	email,
	estado,
	registrado_en,
	email_verificado_en,
	desactivado_en,
	ultimo_acceso_en,
	anonimizado_en
`

// CrearUsuarioParams contiene los datos necesarios
// para crear una cuenta de usuario.
type CrearUsuarioParams struct {
	Email             string
	Estado            string
	RegistradoEn      time.Time
	EmailVerificadoEn *time.Time
}

// Crear inserta un nuevo usuario y devuelve
// el identificador generado por MySQL.
func (r *UsuarioRepository) Crear(
	ctx context.Context,
	params CrearUsuarioParams,
) (uint64, error) {

	const consulta = `
		INSERT INTO usuarios (
			email,
			estado,
			registrado_en,
			email_verificado_en
		)
		VALUES (?, ?, ?, ?)
	`

	resultado, err := r.db.ExecContext(
		ctx,
		consulta,
		params.Email,
		params.Estado,
		params.RegistradoEn.UTC(),
		params.EmailVerificadoEn,
	)

	if err != nil {
		return 0, fmt.Errorf(
			"crear usuario: %w",
			clasificarError(err),
		)
	}

	return obtenerIDInsertado(resultado)
}

// ObtenerPorID recupera un usuario mediante
// su identificador unico.
func (r *UsuarioRepository) ObtenerPorID(
	ctx context.Context,
	id uint64,
) (*models.Usuario, error) {

	const consulta = `
		SELECT ` + columnasUsuario + `
		FROM usuarios
		WHERE id = ?
	`

	fila := r.db.QueryRowContext(
		ctx,
		consulta,
		id,
	)

	usuario, err := leerUsuario(fila)
	if err != nil {
		return nil, fmt.Errorf(
			"obtener usuario por ID: %w",
			err,
		)
	}

	return usuario, nil
}

// ObtenerPorEmail recupera un usuario mediante
// su direccion de correo electronico.
func (r *UsuarioRepository) ObtenerPorEmail(
	ctx context.Context,
	email string,
) (*models.Usuario, error) {

	const consulta = `
		SELECT ` + columnasUsuario + `
		FROM usuarios
		WHERE email = ?
	`

	fila := r.db.QueryRowContext(
		ctx,
		consulta,
		email,
	)

	usuario, err := leerUsuario(fila)
	if err != nil {
		return nil, fmt.Errorf(
			"obtener usuario por email: %w",
			err,
		)
	}

	return usuario, nil
}

// ExisteEmail comprueba si una direccion de correo
// electronico ya se encuentra registrada.
func (r *UsuarioRepository) ExisteEmail(
	ctx context.Context,
	email string,
) (bool, error) {

	const consulta = `
		SELECT EXISTS (
			SELECT 1
			FROM usuarios
			WHERE email = ?
		)
	`

	var existe bool

	err := r.db.QueryRowContext(
		ctx,
		consulta,
		email,
	).Scan(&existe)

	if err != nil {
		return false, fmt.Errorf(
			"comprobar existencia de email: %w",
			clasificarError(err),
		)
	}

	return existe, nil
}

// leerUsuario convierte un registro SQL
// en un modelo Usuario.
func leerUsuario(fila scanner) (*models.Usuario, error) {
	var usuario models.Usuario

	err := fila.Scan(
		&usuario.ID,
		&usuario.Email,
		&usuario.Estado,
		&usuario.RegistradoEn,
		&usuario.EmailVerificadoEn,
		&usuario.DesactivadoEn,
		&usuario.UltimoAccesoEn,
		&usuario.AnonimizadoEn,
	)

	if err != nil {
		return nil, clasificarError(err)
	}

	return &usuario, nil
}
