package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/alejovidela13/convocados/internal/auth"
	"github.com/alejovidela13/convocados/internal/models"
	"github.com/alejovidela13/convocados/internal/repositories"
)

var (
	ErrRegistroDuplicado = errors.New(
		"no se puede completar el registro con esos datos",
	)

	ErrLocalidadInvalida = errors.New(
		"la localidad seleccionada no existe",
	)
)

type RegistroService struct {
	store     *repositories.Store
	location  *time.Location
	limitador *auth.LimitadorCriptografico
}

func NewRegistroService(
	store *repositories.Store,
	location *time.Location,
) *RegistroService {

	return &RegistroService{
		store:     store,
		location:  location,
		limitador: auth.NewLimitadorCriptografico(2),
	}
}

func (s *RegistroService) ConfigurarLimitador(
	limitador *auth.LimitadorCriptografico,
) {
	s.limitador = limitador
}

// ResultadoRegistro contiene datos internos del servicio.
// No debe serializarse directamente en una respuesta HTTP.
type ResultadoRegistro struct {
	UsuarioID         uint64
	JugadorID         uint64
	Email             string
	TokenVerificacion string
	TokenVenceEn      time.Time
}

func (s *RegistroService) Registrar(
	ctx context.Context,
	params RegistroParams,
) (ResultadoRegistro, error) {

	ahora := time.Now().In(s.location)

	datos, err := ValidarRegistro(params, ahora)
	if err != nil {
		return ResultadoRegistro{}, err
	}

	existeEmail, err := s.store.Usuarios.ExisteEmail(
		ctx, datos.Email,
	)
	if err != nil {
		return ResultadoRegistro{}, err
	}

	existeTelefono, err := s.store.Jugadores.ExisteTelefono(
		ctx, datos.Telefono,
	)
	if err != nil {
		return ResultadoRegistro{}, err
	}

	if existeEmail || existeTelefono {
		return ResultadoRegistro{}, ErrRegistroDuplicado
	}

	var hashPassword string

	err = s.limitador.Ejecutar(ctx, func() error {
		var errHash error

		hashPassword, errHash = auth.HashPassword(
			datos.Password,
		)

		return errHash
	})

	if err != nil {
		return ResultadoRegistro{}, err
	}

	token, hashToken, err := auth.GenerarToken()
	if err != nil {
		return ResultadoRegistro{}, err
	}

	fecha := time.Now().UTC().Truncate(time.Microsecond)
	vencimiento := fecha.Add(24 * time.Hour)

	var resultado ResultadoRegistro

	err = s.store.WithinTransaction(
		ctx,
		&sql.TxOptions{
			Isolation: sql.LevelReadCommitted,
		},
		func(repos *repositories.Repositories) error {

			rol, err := repos.Roles.ObtenerPorCodigo(
				ctx, models.RolUsuarioRegistrado,
			)
			if err != nil {
				return err
			}

			usuarioID, err := repos.Usuarios.Crear(
				ctx,
				repositories.CrearUsuarioParams{
					Email:        datos.Email,
					Estado:       models.EstadoUsuarioPendiente,
					RegistradoEn: fecha,
				},
			)
			if err != nil {
				return err
			}

			jugadorID, err := repos.Jugadores.Crear(
				ctx,
				repositories.CrearJugadorParams{
					UsuarioID:            &usuarioID,
					LocalidadID:          &datos.LocalidadID,
					NombreCompleto:       datos.NombreCompleto,
					TelefonoNormalizado:  datos.Telefono,
					FechaNacimiento:      &datos.FechaNacimiento,
					EstadoIdentidad:      models.EstadoIdentidadRegistrada,
					MayoriaEdadDeclarada: true,
					CreadoEn:             fecha,
				},
			)
			if err != nil {
				if errors.Is(
					err,
					repositories.ErrIntegridadReferencial,
				) {
					return ErrLocalidadInvalida
				}

				return err
			}

			_, err = repos.MetodosAutenticacion.Crear(
				ctx,
				repositories.CrearMetodoAutenticacionParams{
					UsuarioID:      usuarioID,
					Tipo:           models.TipoAutenticacionPassword,
					Estado:         models.EstadoMetodoAutenticacionActivo,
					HashContrasena: &hashPassword,
					VinculadoEn:    fecha,
				},
			)
			if err != nil {
				return err
			}

			_, err = repos.AsignacionesRol.Crear(
				ctx,
				repositories.CrearAsignacionRolParams{
					UsuarioID:  usuarioID,
					RolID:      rol.ID,
					AsignadoEn: fecha,
				},
			)
			if err != nil {
				return err
			}

			_, err = repos.TokensSeguridad.Crear(
				ctx,
				repositories.CrearTokenSeguridadParams{
					UsuarioID:      &usuarioID,
					HashToken:      hashToken,
					Finalidad:      models.FinalidadTokenVerificacionEmail,
					EmitidoEn:      fecha,
					VenceEn:        vencimiento,
					Estado:         models.EstadoTokenVigente,
					EmailPendiente: &datos.Email,
				},
			)
			if err != nil {
				return err
			}

			resultado = ResultadoRegistro{
				UsuarioID:         usuarioID,
				JugadorID:         jugadorID,
				Email:             datos.Email,
				TokenVerificacion: token,
				TokenVenceEn:      vencimiento,
			}

			return nil
		},
	)

	if err != nil {
		if errors.Is(err, repositories.ErrDuplicado) {
			return ResultadoRegistro{}, ErrRegistroDuplicado
		}

		return ResultadoRegistro{}, fmt.Errorf(
			"registrar usuario: %w", err,
		)
	}

	return resultado, nil
}
