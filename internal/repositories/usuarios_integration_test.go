//go:build integration

package repositories

import (
	"context"
	"errors"
	"testing"
	"time"
)

// crearUsuarioPrueba inserta un usuario ficticio
// utilizando el repositorio recibido.
func crearUsuarioPrueba(
	t *testing.T,
	ctx context.Context,
	repos *Repositories,
) (uint64, string) {

	t.Helper()

	email := emailPrueba(t)

	id, err := repos.Usuarios.Crear(
		ctx,
		CrearUsuarioParams{
			Email:        email,
			Estado:       "estado_prueba",
			RegistradoEn: ahoraPrueba(),
		},
	)

	if err != nil {
		t.Fatalf("crear usuario de prueba: %v", err)
	}

	if id == 0 {
		t.Fatal("identificador de usuario invalido")
	}

	return id, email
}

func TestIntegracionUsuarioCrearYObtener(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	email := emailPrueba(t)
	fecha := ahoraPrueba()

	id, err := repos.Usuarios.Crear(
		ctx,
		CrearUsuarioParams{
			Email:        email,
			Estado:       "estado_prueba",
			RegistradoEn: fecha,
		},
	)

	if err != nil {
		t.Fatalf("crear usuario: %v", err)
	}

	usuario, err := repos.Usuarios.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatalf("obtener usuario: %v", err)
	}

	if usuario.ID != id {
		t.Fatal("el ID recuperado no coincide")
	}

	if usuario.Email == nil || *usuario.Email != email {
		t.Fatal("el email recuperado no coincide")
	}

	if usuario.Estado != "estado_prueba" {
		t.Fatal("el estado recuperado no coincide")
	}

	if !usuario.RegistradoEn.Equal(fecha) {
		t.Fatal("la fecha de registro no coincide")
	}

	if usuario.EmailVerificadoEn != nil ||
		usuario.DesactivadoEn != nil ||
		usuario.UltimoAccesoEn != nil ||
		usuario.AnonimizadoEn != nil {

		t.Fatal("se esperaban campos opcionales nulos")
	}

	porEmail, err := repos.Usuarios.ObtenerPorEmail(
		ctx,
		email,
	)
	if err != nil {
		t.Fatalf("buscar por email: %v", err)
	}

	if porEmail.ID != id {
		t.Fatal("la busqueda por email devolvio otro usuario")
	}

	existe, err := repos.Usuarios.ExisteEmail(ctx, email)
	if err != nil {
		t.Fatalf("comprobar email: %v", err)
	}

	if !existe {
		t.Fatal("el email deberia existir")
	}
}

func TestIntegracionUsuarioEmailDuplicado(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	_, email := crearUsuarioPrueba(t, ctx, repos)

	_, err := repos.Usuarios.Crear(
		ctx,
		CrearUsuarioParams{
			Email:        email,
			Estado:       "estado_prueba",
			RegistradoEn: ahoraPrueba(),
		},
	)

	if !errors.Is(err, ErrDuplicado) {
		t.Fatalf("se esperaba ErrDuplicado, obtenido: %v", err)
	}
}

func TestIntegracionUsuarioNoEncontrado(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	email := emailPrueba(t)

	_, err := repos.Usuarios.ObtenerPorEmail(ctx, email)

	if !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado: %v", err)
	}

	existe, err := repos.Usuarios.ExisteEmail(ctx, email)
	if err != nil {
		t.Fatalf("comprobar email inexistente: %v", err)
	}

	if existe {
		t.Fatal("el email no deberia existir")
	}
}

func TestIntegracionUsuarioVerificarEmail(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	id, email := crearUsuarioPrueba(t, ctx, repos)

	fecha := ahoraPrueba()

	err := repos.Usuarios.MarcarEmailVerificado(
		ctx,
		id,
		email,
		fecha,
	)

	if err != nil {
		t.Fatalf("verificar email: %v", err)
	}

	usuario, err := repos.Usuarios.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatalf("obtener usuario: %v", err)
	}

	if !usuario.TieneEmailVerificado() {
		t.Fatal("el email deberia estar verificado")
	}

	if !usuario.EmailVerificadoEn.Equal(fecha) {
		t.Fatal("la fecha de verificacion no coincide")
	}

	err = repos.Usuarios.MarcarEmailVerificado(
		ctx,
		id,
		email,
		fecha,
	)

	if !errors.Is(err, ErrConflictoConcurrente) {
		t.Fatalf("se esperaba conflicto de verificacion: %v", err)
	}
}

func TestIntegracionUsuarioCambiarEmail(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	id, emailAnterior := crearUsuarioPrueba(t, ctx, repos)

	err := repos.Usuarios.MarcarEmailVerificado(
		ctx,
		id,
		emailAnterior,
		ahoraPrueba(),
	)

	if err != nil {
		t.Fatalf("verificar email anterior: %v", err)
	}

	emailNuevo := emailPrueba(t)

	err = repos.Usuarios.ActualizarEmail(
		ctx,
		id,
		emailNuevo,
	)

	if err != nil {
		t.Fatalf("actualizar email: %v", err)
	}

	usuario, err := repos.Usuarios.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatalf("obtener usuario: %v", err)
	}

	if usuario.Email == nil || *usuario.Email != emailNuevo {
		t.Fatal("el email no fue actualizado")
	}

	if usuario.EmailVerificadoEn != nil {
		t.Fatal("se conservo una verificacion anterior")
	}

	err = repos.Usuarios.MarcarEmailVerificado(
		ctx,
		id,
		emailAnterior,
		ahoraPrueba(),
	)

	if !errors.Is(err, ErrConflictoConcurrente) {
		t.Fatalf("el email anterior no debe verificarse: %v", err)
	}
}

func TestIntegracionUsuarioEstadoYAcceso(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	id, _ := crearUsuarioPrueba(t, ctx, repos)

	fecha := ahoraPrueba()

	err := repos.Usuarios.RegistrarUltimoAcceso(
		ctx,
		id,
		fecha,
	)
	if err != nil {
		t.Fatalf("registrar acceso: %v", err)
	}

	err = repos.Usuarios.RegistrarUltimoAcceso(
		ctx,
		id,
		fecha.Add(-time.Hour),
	)
	if err != nil {
		t.Fatalf("registrar acceso anterior: %v", err)
	}

	usuario, err := repos.Usuarios.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatalf("obtener usuario: %v", err)
	}

	if usuario.UltimoAccesoEn == nil ||
		!usuario.UltimoAccesoEn.Equal(fecha) {

		t.Fatal("el ultimo acceso no debe retroceder")
	}

	err = repos.Usuarios.RegistrarDesactivacion(
		ctx,
		id,
		"desactivado_prueba",
		fecha,
	)
	if err != nil {
		t.Fatalf("desactivar usuario: %v", err)
	}

	usuario, err = repos.Usuarios.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatalf("obtener usuario desactivado: %v", err)
	}

	if usuario.Estado != "desactivado_prueba" ||
		usuario.DesactivadoEn == nil ||
		!usuario.DesactivadoEn.Equal(fecha) {

		t.Fatal("la desactivacion no fue registrada")
	}

	err = repos.Usuarios.RegistrarReactivacion(
		ctx,
		id,
		"estado_prueba",
	)
	if err != nil {
		t.Fatalf("reactivar usuario: %v", err)
	}

	usuario, err = repos.Usuarios.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatalf("obtener usuario reactivado: %v", err)
	}

	if usuario.Estado != "estado_prueba" ||
		usuario.DesactivadoEn != nil {

		t.Fatal("la reactivacion no fue registrada")
	}

	err = repos.Usuarios.ActualizarEstado(
		ctx,
		id,
		"nuevo_estado_prueba",
	)
	if err != nil {
		t.Fatalf("actualizar estado: %v", err)
	}

	usuario, err = repos.Usuarios.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatalf("obtener estado actualizado: %v", err)
	}

	if usuario.Estado != "nuevo_estado_prueba" {
		t.Fatal("el estado no fue actualizado")
	}
}
