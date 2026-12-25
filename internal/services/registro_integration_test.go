//go:build integration

package services

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"testing"
	"time"

	"github.com/alejovidela13/convocados/internal/auth"
	"github.com/alejovidela13/convocados/internal/models"
	"github.com/alejovidela13/convocados/internal/repositories"
)

func identificadorPrueba(t *testing.T) string {
	t.Helper()

	var datos [12]byte

	if _, err := rand.Read(datos[:]); err != nil {
		t.Fatal(err)
	}

	return hex.EncodeToString(datos[:])
}

func telefonoPrueba(t *testing.T) string {
	t.Helper()

	numero, err := rand.Int(
		rand.Reader,
		big.NewInt(1000000000000),
	)
	if err != nil {
		t.Fatal(err)
	}

	return fmt.Sprintf("+999%012d", numero.Int64())
}

func crearLocalidadPrueba(
	t *testing.T,
	ctx context.Context,
	db *sql.DB,
) uint64 {

	t.Helper()

	resultado, err := db.ExecContext(
		ctx,
		`INSERT INTO localidades (
			nombre, departamento, provincia, pais
		) VALUES (?, ?, ?, ?)`,
		"Prueba-"+identificadorPrueba(t),
		"Departamento de prueba",
		"Provincia de prueba",
		"AR",
	)
	if err != nil {
		t.Fatal(err)
	}

	id, err := resultado.LastInsertId()
	if err != nil || id <= 0 {
		t.Fatalf("ID de localidad invalido: %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(), 10*time.Second,
		)
		defer cancel()

		_, err := db.ExecContext(
			ctx,
			"DELETE FROM localidades WHERE id = ?",
			id,
		)
		if err != nil {
			t.Error(err)
		}
	})

	return uint64(id)
}

func limpiarRegistroPrueba(
	t *testing.T,
	db *sql.DB,
	email string,
) {
	t.Helper()

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(), 10*time.Second,
		)
		defer cancel()

		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer tx.Rollback()

		var usuarioID uint64

		err = tx.QueryRowContext(
			ctx,
			"SELECT id FROM usuarios WHERE email = ?",
			email,
		).Scan(&usuarioID)

		if errors.Is(err, sql.ErrNoRows) {
			return
		}

		if err != nil {
			t.Error(err)
			return
		}

		consultas := []string{
			"DELETE FROM tokens_seguridad WHERE usuario_id = ?",
			"DELETE FROM sesiones WHERE usuario_id = ?",
			"DELETE FROM asignaciones_rol WHERE usuario_id = ?",
			"DELETE FROM metodos_autenticacion WHERE usuario_id = ?",
			"DELETE FROM jugadores WHERE usuario_id = ?",
			"DELETE FROM usuarios WHERE id = ?",
		}

		for _, consulta := range consultas {
			_, err := tx.ExecContext(
				ctx, consulta, usuarioID,
			)
			if err != nil {
				t.Error(err)
				return
			}
		}

		if err := tx.Commit(); err != nil {
			t.Error(err)
		}
	})
}

func prepararRegistroPrueba(
	t *testing.T,
) (
	context.Context,
	*sql.DB,
	*RegistroService,
	RegistroParams,
) {

	t.Helper()

	db := abrirBasePruebas(t)
	ctx := contextoIntegracion(t)

	localidadID := crearLocalidadPrueba(t, ctx, db)

	params := registroValidoPrueba()
	params.LocalidadID = localidadID
	params.Email = identificadorPrueba(t) + "@example.com"
	params.Telefono = telefonoPrueba(t)

	limpiarRegistroPrueba(t, db, params.Email)

	location, err := time.LoadLocation(
		"America/Argentina/Mendoza",
	)
	if err != nil {
		t.Fatal(err)
	}

	servicio := NewRegistroService(
		repositories.NewStore(db),
		location,
	)

	return ctx, db, servicio, params
}

func comprobarUsuarioInexistente(
	t *testing.T,
	ctx context.Context,
	db *sql.DB,
	email string,
) {
	t.Helper()

	repos := repositories.New(db)

	existe, err := repos.Usuarios.ExisteEmail(
		ctx, email,
	)
	if err != nil {
		t.Fatal(err)
	}

	if existe {
		t.Fatal("no deberia existir el usuario")
	}
}

func TestIntegracionRegistroCorrecto(t *testing.T) {
	ctx, db, servicio, params :=
		prepararRegistroPrueba(t)

	resultado, err := servicio.Registrar(ctx, params)
	if err != nil {
		t.Fatal(err)
	}

	if resultado.UsuarioID == 0 ||
		resultado.JugadorID == 0 ||
		resultado.Email != params.Email ||
		resultado.TokenVerificacion == "" {

		t.Fatal("resultado de registro incorrecto")
	}

	repos := repositories.New(db)

	usuario, err := repos.Usuarios.ObtenerPorID(
		ctx, resultado.UsuarioID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if usuario.Estado != models.EstadoUsuarioPendiente ||
		usuario.TieneEmailVerificado() {

		t.Fatal("la cuenta debe quedar pendiente")
	}

	jugador, err := repos.Jugadores.ObtenerPorID(
		ctx, resultado.JugadorID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if jugador.UsuarioID == nil ||
		*jugador.UsuarioID != usuario.ID ||
		jugador.LocalidadID == nil ||
		*jugador.LocalidadID != params.LocalidadID ||
		jugador.TelefonoNormalizado == nil ||
		*jugador.TelefonoNormalizado != params.Telefono ||
		jugador.TieneTelefonoVerificado() ||
		jugador.EstadoIdentidad != models.EstadoIdentidadRegistrada ||
		!jugador.MayoriaEdadDeclarada {

		t.Fatal("identidad del jugador incorrecta")
	}

	metodos, err :=
		repos.MetodosAutenticacion.ListarPorUsuario(
			ctx, usuario.ID,
		)
	if err != nil {
		t.Fatal(err)
	}

	if len(metodos) != 1 ||
		metodos[0].Tipo != models.TipoAutenticacionPassword ||
		metodos[0].Estado != models.EstadoMetodoAutenticacionActivo ||
		metodos[0].HashContrasena == nil {

		t.Fatal("metodo de autenticacion incorrecto")
	}

	hashPassword := *metodos[0].HashContrasena

	if hashPassword == params.Password {
		t.Fatal("la contrasena no debe almacenarse en texto plano")
	}

	coincide, err := auth.VerificarPassword(
		params.Password, hashPassword,
	)
	if err != nil || !coincide {
		t.Fatal("hash de contrasena incorrecto")
	}

	tieneRol, err :=
		repos.AsignacionesRol.TieneRolActivo(
			ctx, usuario.ID, models.RolUsuarioRegistrado,
		)
	if err != nil || !tieneRol {
		t.Fatal("falta el rol de usuario registrado")
	}

	hashToken, err := auth.HashToken(
		resultado.TokenVerificacion,
	)
	if err != nil {
		t.Fatal(err)
	}

	token, err := repos.TokensSeguridad.ObtenerPorHashToken(
		ctx, hashToken,
	)
	if err != nil {
		t.Fatal(err)
	}

	if token.UsuarioID == nil ||
		*token.UsuarioID != usuario.ID ||
		token.Finalidad != models.FinalidadTokenVerificacionEmail ||
		token.Estado != models.EstadoTokenVigente ||
		token.EmailPendiente == nil ||
		*token.EmailPendiente != params.Email ||
		token.FueUtilizado() ||
		token.EstaRevocado() ||
		token.VenceEn.Sub(token.EmitidoEn) != 24*time.Hour ||
		!token.VenceEn.Equal(resultado.TokenVenceEn) {

		t.Fatal("token de verificacion incorrecto")
	}
}

func TestIntegracionRegistroEmailDuplicado(t *testing.T) {
	ctx, db, servicio, params :=
		prepararRegistroPrueba(t)

	_, err := servicio.Registrar(ctx, params)
	if err != nil {
		t.Fatal(err)
	}

	otroTelefono := telefonoPrueba(t)
	params.Telefono = otroTelefono

	_, err = servicio.Registrar(ctx, params)

	if !errors.Is(err, ErrRegistroDuplicado) {
		t.Fatalf("se esperaba ErrRegistroDuplicado: %v", err)
	}

	existe, err := repositories.New(db).
		Jugadores.ExisteTelefono(ctx, otroTelefono)

	if err != nil {
		t.Fatal(err)
	}

	if existe {
		t.Fatal("no debe crearse otro jugador")
	}
}

func TestIntegracionRegistroTelefonoDuplicado(t *testing.T) {
	ctx, db, servicio, params :=
		prepararRegistroPrueba(t)

	_, err := servicio.Registrar(ctx, params)
	if err != nil {
		t.Fatal(err)
	}

	params.Email = identificadorPrueba(t) + "@example.com"

	limpiarRegistroPrueba(t, db, params.Email)

	_, err = servicio.Registrar(ctx, params)

	if !errors.Is(err, ErrRegistroDuplicado) {
		t.Fatalf("se esperaba ErrRegistroDuplicado: %v", err)
	}

	comprobarUsuarioInexistente(
		t, ctx, db, params.Email,
	)
}

func TestIntegracionRegistroLocalidadInexistente(t *testing.T) {
	ctx, db, servicio, params :=
		prepararRegistroPrueba(t)

	params.LocalidadID = ^uint64(0)

	_, err := servicio.Registrar(ctx, params)

	if !errors.Is(err, ErrLocalidadInvalida) {
		t.Fatalf("se esperaba ErrLocalidadInvalida: %v", err)
	}

	comprobarUsuarioInexistente(
		t, ctx, db, params.Email,
	)

	existe, err := repositories.New(db).
		Jugadores.ExisteTelefono(ctx, params.Telefono)

	if err != nil {
		t.Fatal(err)
	}

	if existe {
		t.Fatal("la transaccion debio revertirse")
	}
}

func TestIntegracionRegistroDatosInvalidos(t *testing.T) {
	ctx, db, servicio, params :=
		prepararRegistroPrueba(t)

	params.Password = "12345678"

	_, err := servicio.Registrar(ctx, params)

	var validacion ErroresValidacion

	if !errors.As(err, &validacion) {
		t.Fatal("se esperaban errores de validacion")
	}

	comprobarUsuarioInexistente(
		t, ctx, db, params.Email,
	)
}

func TestIntegracionRegistroConcurrente(t *testing.T) {
	ctx, db, servicio, params :=
		prepararRegistroPrueba(t)

	var wg sync.WaitGroup

	inicio := make(chan struct{})
	resultados := make(chan error, 2)

	for i := 0; i < 2; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			<-inicio

			_, err := servicio.Registrar(ctx, params)
			resultados <- err
		}()
	}

	close(inicio)
	wg.Wait()
	close(resultados)

	exitos := 0
	duplicados := 0

	for err := range resultados {
		switch {
		case err == nil:
			exitos++

		case errors.Is(err, ErrRegistroDuplicado):
			duplicados++

		default:
			t.Fatalf("error inesperado: %v", err)
		}
	}

	if exitos != 1 || duplicados != 1 {
		t.Fatalf(
			"exitos: %d; duplicados: %d",
			exitos, duplicados,
		)
	}

	var cantidad int

	err := db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM usuarios WHERE email = ?",
		params.Email,
	).Scan(&cantidad)

	if err != nil {
		t.Fatal(err)
	}

	if cantidad != 1 {
		t.Fatal("debe existir una sola cuenta")
	}
}
