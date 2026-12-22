//go:build integration

package repositories

import (
	"context"
	"errors"
	"testing"
	"time"
)

// crearJugadorPrueba crea un jugador ficticio.
// Si usuarioID es nil, representa un invitado.
func crearJugadorPrueba(
	t *testing.T,
	ctx context.Context,
	repos *Repositories,
	usuarioID *uint64,
) (uint64, string) {

	t.Helper()

	telefono := telefonoPrueba(t)

	id, err := repos.Jugadores.Crear(
		ctx,
		CrearJugadorParams{
			UsuarioID:            usuarioID,
			NombreCompleto:       "Jugador de prueba",
			TelefonoNormalizado:  telefono,
			EstadoIdentidad:      "identidad_prueba",
			MayoriaEdadDeclarada: true,
			CreadoEn:             ahoraPrueba(),
		},
	)

	if err != nil {
		t.Fatalf("crear jugador de prueba: %v", err)
	}

	if id == 0 {
		t.Fatal("identificador de jugador invalido")
	}

	return id, telefono
}

func TestIntegracionJugadorInvitado(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	id, telefono := crearJugadorPrueba(
		t,
		ctx,
		repos,
		nil,
	)

	jugador, err := repos.Jugadores.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatalf("obtener jugador: %v", err)
	}

	if jugador.ID != id {
		t.Fatal("el ID recuperado no coincide")
	}

	if jugador.TieneCuentaVinculada() {
		t.Fatal("el invitado no debe tener una cuenta")
	}

	if jugador.TelefonoNormalizado == nil ||
		*jugador.TelefonoNormalizado != telefono {

		t.Fatal("el telefono recuperado no coincide")
	}

	if jugador.NombreCompleto == nil ||
		*jugador.NombreCompleto != "Jugador de prueba" {

		t.Fatal("el nombre recuperado no coincide")
	}

	if !jugador.MayoriaEdadDeclarada {
		t.Fatal("no se conservo la declaracion de edad")
	}

	if jugador.FechaNacimiento != nil ||
		jugador.LocalidadID != nil ||
		jugador.TelefonoVerificadoEn != nil ||
		jugador.AnonimizadoEn != nil {

		t.Fatal("se esperaban campos opcionales nulos")
	}

	porTelefono, err := repos.Jugadores.ObtenerPorTelefono(
		ctx,
		telefono,
	)
	if err != nil {
		t.Fatalf("buscar por telefono: %v", err)
	}

	if porTelefono.ID != id {
		t.Fatal("la busqueda devolvio otro jugador")
	}

	existe, err := repos.Jugadores.ExisteTelefono(
		ctx,
		telefono,
	)
	if err != nil {
		t.Fatalf("comprobar telefono: %v", err)
	}

	if !existe {
		t.Fatal("el telefono deberia existir")
	}
}

func TestIntegracionJugadorRegistrado(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	nacimiento := time.Date(
		2000, time.January, 15,
		0, 0, 0, 0,
		time.FixedZone("UTC+10", 10*60*60),
	)

	id, err := repos.Jugadores.Crear(
		ctx,
		CrearJugadorParams{
			UsuarioID:            &usuarioID,
			NombreCompleto:       "Jugador registrado",
			TelefonoNormalizado:  telefonoPrueba(t),
			FechaNacimiento:      &nacimiento,
			EstadoIdentidad:      "identidad_prueba",
			MayoriaEdadDeclarada: true,
			CreadoEn:             ahoraPrueba(),
		},
	)

	if err != nil {
		t.Fatalf("crear jugador registrado: %v", err)
	}

	jugador, err := repos.Jugadores.ObtenerPorUsuarioID(
		ctx,
		usuarioID,
	)
	if err != nil {
		t.Fatalf("buscar jugador registrado: %v", err)
	}

	if jugador.ID != id {
		t.Fatal("el jugador recuperado no coincide")
	}

	if jugador.UsuarioID == nil ||
		*jugador.UsuarioID != usuarioID {

		t.Fatal("la vinculacion no coincide")
	}

	if jugador.FechaNacimiento == nil {
		t.Fatal("falta la fecha de nacimiento")
	}

	if jugador.FechaNacimiento.Format("2006-01-02") !=
		"2000-01-15" {

		t.Fatal("la fecha de nacimiento fue alterada")
	}
}

func TestIntegracionJugadorTelefonoDuplicado(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	_, telefono := crearJugadorPrueba(t, ctx, repos, nil)

	_, err := repos.Jugadores.Crear(
		ctx,
		CrearJugadorParams{
			NombreCompleto:       "Otro jugador",
			TelefonoNormalizado:  telefono,
			EstadoIdentidad:      "identidad_prueba",
			MayoriaEdadDeclarada: true,
			CreadoEn:             ahoraPrueba(),
		},
	)

	if !errors.Is(err, ErrDuplicado) {
		t.Fatalf("se esperaba ErrDuplicado: %v", err)
	}
}

func TestIntegracionJugadorActualizarDatos(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	id, _ := crearJugadorPrueba(t, ctx, repos, nil)

	nacimiento := time.Date(
		1999, time.June, 20,
		0, 0, 0, 0,
		time.UTC,
	)

	err := repos.Jugadores.ActualizarDatosPersonales(
		ctx,
		id,
		ActualizarDatosPersonalesParams{
			NombreCompleto:       "Nombre actualizado",
			FechaNacimiento:      &nacimiento,
			MayoriaEdadDeclarada: true,
		},
	)

	if err != nil {
		t.Fatalf("actualizar datos: %v", err)
	}

	jugador, err := repos.Jugadores.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatalf("obtener jugador: %v", err)
	}

	if jugador.NombreCompleto == nil ||
		*jugador.NombreCompleto != "Nombre actualizado" {

		t.Fatal("el nombre no fue actualizado")
	}

	if jugador.FechaNacimiento == nil ||
		jugador.FechaNacimiento.Format("2006-01-02") !=
			"1999-06-20" {

		t.Fatal("la fecha de nacimiento no fue actualizada")
	}
}

func TestIntegracionJugadorCambiarTelefono(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	id, telefono := crearJugadorPrueba(t, ctx, repos, nil)

	err := repos.Jugadores.MarcarTelefonoVerificado(
		ctx,
		id,
		telefono,
		ahoraPrueba(),
	)
	if err != nil {
		t.Fatalf("verificar telefono: %v", err)
	}

	err = repos.Jugadores.ActualizarTelefono(
		ctx,
		id,
		telefono,
	)
	if err != nil {
		t.Fatalf("conservar telefono: %v", err)
	}

	jugador, err := repos.Jugadores.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatalf("obtener jugador: %v", err)
	}

	if !jugador.TieneTelefonoVerificado() {
		t.Fatal("se perdio la verificacion del mismo telefono")
	}

	telefonoNuevo := telefonoPrueba(t)

	err = repos.Jugadores.ActualizarTelefono(
		ctx,
		id,
		telefonoNuevo,
	)
	if err != nil {
		t.Fatalf("actualizar telefono: %v", err)
	}

	jugador, err = repos.Jugadores.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatalf("obtener jugador actualizado: %v", err)
	}

	if jugador.TelefonoNormalizado == nil ||
		*jugador.TelefonoNormalizado != telefonoNuevo {

		t.Fatal("el telefono no fue actualizado")
	}

	if jugador.TelefonoVerificadoEn != nil {
		t.Fatal("se conservo una verificacion anterior")
	}

	err = repos.Jugadores.MarcarTelefonoVerificado(
		ctx,
		id,
		telefono,
		ahoraPrueba(),
	)

	if !errors.Is(err, ErrConflictoConcurrente) {
		t.Fatalf("el telefono anterior no debe verificarse: %v", err)
	}
}

func TestIntegracionJugadorVincularUsuario(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	jugadorID, _ := crearJugadorPrueba(
		t,
		ctx,
		repos,
		nil,
	)

	_, err := repos.Usuarios.ObtenerPorIDParaActualizar(
		ctx,
		usuarioID,
	)
	if err != nil {
		t.Fatalf("bloquear usuario: %v", err)
	}

	_, err = repos.Jugadores.ObtenerPorIDParaActualizar(
		ctx,
		jugadorID,
	)
	if err != nil {
		t.Fatalf("bloquear jugador: %v", err)
	}

	err = repos.Jugadores.VincularUsuario(
		ctx,
		jugadorID,
		usuarioID,
		"vinculado_prueba",
	)
	if err != nil {
		t.Fatalf("vincular jugador: %v", err)
	}

	jugador, err := repos.Jugadores.ObtenerPorUsuarioID(
		ctx,
		usuarioID,
	)
	if err != nil {
		t.Fatalf("obtener jugador vinculado: %v", err)
	}

	if jugador.ID != jugadorID {
		t.Fatal("no se conservo el ID original del jugador")
	}

	if jugador.EstadoIdentidad != "vinculado_prueba" {
		t.Fatal("el estado de identidad no fue actualizado")
	}

	err = repos.Jugadores.VincularUsuario(
		ctx,
		jugadorID,
		usuarioID,
		"vinculado_prueba",
	)

	if !errors.Is(err, ErrConflictoConcurrente) {
		t.Fatalf("se esperaba conflicto de vinculacion: %v", err)
	}
}

func TestIntegracionJugadorUsuarioDuplicado(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	crearJugadorPrueba(t, ctx, repos, &usuarioID)

	_, err := repos.Jugadores.Crear(
		ctx,
		CrearJugadorParams{
			UsuarioID:            &usuarioID,
			NombreCompleto:       "Segundo jugador",
			TelefonoNormalizado:  telefonoPrueba(t),
			EstadoIdentidad:      "identidad_prueba",
			MayoriaEdadDeclarada: true,
			CreadoEn:             ahoraPrueba(),
		},
	)

	if !errors.Is(err, ErrDuplicado) {
		t.Fatalf("se esperaba ErrDuplicado: %v", err)
	}
}
