package repositories

import (
	"context"
	"fmt"

	"github.com/alejovidela13/convocados/internal/models"
)

type RolRepository struct {
	db DBTX
}

func NewRolRepository(db DBTX) *RolRepository {
	return &RolRepository{db: db}
}

const columnasRol = `
	id,
	codigo,
	nombre,
	descripcion
`

func (r *RolRepository) ObtenerPorID(
	ctx context.Context,
	id uint64,
) (*models.Rol, error) {

	consulta := `
		SELECT ` + columnasRol + `
		FROM roles
		WHERE id = ?
	`

	return leerRol(
		r.db.QueryRowContext(ctx, consulta, id),
	)
}

func (r *RolRepository) ObtenerPorCodigo(
	ctx context.Context,
	codigo string,
) (*models.Rol, error) {

	consulta := `
		SELECT ` + columnasRol + `
		FROM roles
		WHERE codigo = ?
	`

	return leerRol(
		r.db.QueryRowContext(ctx, consulta, codigo),
	)
}

func (r *RolRepository) Listar(
	ctx context.Context,
) ([]models.Rol, error) {

	consulta := `
		SELECT ` + columnasRol + `
		FROM roles
		ORDER BY id ASC
	`

	filas, err := r.db.QueryContext(ctx, consulta)
	if err != nil {
		return nil, fmt.Errorf(
			"listar roles: %w", clasificarError(err),
		)
	}
	defer filas.Close()

	roles := make([]models.Rol, 0)

	for filas.Next() {
		rol, err := leerRol(filas)
		if err != nil {
			return nil, err
		}

		roles = append(roles, *rol)
	}

	if err := filas.Err(); err != nil {
		return nil, clasificarError(err)
	}

	return roles, nil
}

func leerRol(fila scanner) (*models.Rol, error) {
	var rol models.Rol

	err := fila.Scan(
		&rol.ID,
		&rol.Codigo,
		&rol.Nombre,
		&rol.Descripcion,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"leer rol: %w", clasificarError(err),
		)
	}

	return &rol, nil
}
