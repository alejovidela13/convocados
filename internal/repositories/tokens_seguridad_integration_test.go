//go:build integration

package repositories

import (
	"context"
	"crypto/rand"
	"errors"
	"testing"
	"time"
)

func crearTokenPrueba(
	t *testing.T,
	ctx context.Context,
	repos *Repositories,
	usuarioID uint64,
	finalidad string,
) (uint64, [32]byte) {
	t.Helper()

	var hash [32]byte
	if _, err := rand.Read(hash[:]); err != nil {
		t.Fatal(err)
	}

	ahora := ahoraPrueba()

	id, err := repos.TokensSeguridad.Crear(
		ctx,
		CrearTokenSeguridadParams{
			UsuarioID: &usuarioID,
			HashToken: hash,
			Finalidad: finalidad,
			EmitidoEn: ahora,
			VenceEn:   ahora.Add(time.Hour),
			Estado:    "vigente_prueba",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	return id, hash
}

func TestIntegracionTokenSeguridadCrearYConsultar(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	id, hash := crearTokenPrueba(
		t, ctx, repos, usuarioID, "verificacion_prueba",
	)

	token, err := repos.TokensSeguridad.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	if token.UsuarioID == nil ||
		*token.UsuarioID != usuarioID ||
		token.HashToken != hash ||
		token.Finalidad != "verificacion_prueba" {
		t.Fatal("datos del token incorrectos")
	}

	token, err = repos.TokensSeguridad.ObtenerPorHashToken(ctx, hash)
	if err != nil {
		t.Fatal(err)
	}

	if token.ID != id ||
		token.FueUtilizado() ||
		token.EstaRevocado() {
		t.Fatal("token recuperado incorrectamente")
	}
}

func TestIntegracionTokenSeguridadDuplicado(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	_, hash := crearTokenPrueba(
		t, ctx, repos, usuarioID, "verificacion_prueba",
	)

	ahora := ahoraPrueba()

	_, err := repos.TokensSeguridad.Crear(
		ctx,
		CrearTokenSeguridadParams{
			UsuarioID: &usuarioID,
			HashToken: hash,
			Finalidad: "verificacion_prueba",
			EmitidoEn: ahora,
			VenceEn:   ahora.Add(time.Hour),
			Estado:    "vigente_prueba",
		},
	)

	if !errors.Is(err, ErrDuplicado) {
		t.Fatalf("se esperaba ErrDuplicado: %v", err)
	}
}

func TestIntegracionTokenSeguridadConsumo(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	id, _ := crearTokenPrueba(
		t, ctx, repos, usuarioID, "recuperacion_prueba",
	)

	fecha := ahoraPrueba()

	err := repos.TokensSeguridad.Consumir(
		ctx, id, "otra_finalidad",
		"vigente_prueba", "usado_prueba", fecha,
	)
	if !errors.Is(err, ErrConflictoConcurrente) {
		t.Fatalf("se esperaba rechazo de finalidad: %v", err)
	}

	err = repos.TokensSeguridad.Consumir(
		ctx, id, "recuperacion_prueba",
		"vigente_prueba", "usado_prueba", fecha,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = repos.TokensSeguridad.Consumir(
		ctx, id, "recuperacion_prueba",
		"vigente_prueba", "usado_prueba", fecha,
	)
	if !errors.Is(err, ErrConflictoConcurrente) {
		t.Fatalf("se esperaba rechazo del segundo uso: %v", err)
	}

	token, err := repos.TokensSeguridad.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	if !token.FueUtilizado() ||
		token.Estado != "usado_prueba" ||
		!token.UsadoEn.Equal(fecha) {
		t.Fatal("consumo incorrecto")
	}
}

func TestIntegracionTokenSeguridadVencimiento(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	id, _ := crearTokenPrueba(
		t, ctx, repos, usuarioID, "recuperacion_prueba",
	)

	token, err := repos.TokensSeguridad.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	err = repos.TokensSeguridad.Consumir(
		ctx, id, "recuperacion_prueba",
		"vigente_prueba", "usado_prueba", token.VenceEn,
	)
	if !errors.Is(err, ErrConflictoConcurrente) {
		t.Fatalf("se esperaba rechazo por vencimiento: %v", err)
	}
}

func TestIntegracionTokenSeguridadRevocacion(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	id, _ := crearTokenPrueba(
		t, ctx, repos, usuarioID, "verificacion_prueba",
	)

	fecha := ahoraPrueba()

	err := repos.TokensSeguridad.Revocar(
		ctx, id, "revocado_prueba", fecha,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = repos.TokensSeguridad.Revocar(
		ctx, id, "revocado_prueba", fecha.Add(time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	token, err := repos.TokensSeguridad.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	if !token.EstaRevocado() ||
		!token.RevocadoEn.Equal(fecha) {
		t.Fatal("revocacion incorrecta")
	}

	err = repos.TokensSeguridad.Consumir(
		ctx, id, "verificacion_prueba",
		"vigente_prueba", "usado_prueba", fecha,
	)
	if !errors.Is(err, ErrConflictoConcurrente) {
		t.Fatalf("se esperaba rechazo de token revocado: %v", err)
	}
}

func TestIntegracionTokenSeguridadRevocacionSelectiva(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)
	otroUsuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	id1, _ := crearTokenPrueba(
		t, ctx, repos, usuarioID, "recuperacion_prueba",
	)
	id2, _ := crearTokenPrueba(
		t, ctx, repos, usuarioID, "recuperacion_prueba",
	)
	id3, _ := crearTokenPrueba(
		t, ctx, repos, usuarioID, "verificacion_prueba",
	)
	id4, _ := crearTokenPrueba(
		t, ctx, repos, otroUsuarioID, "recuperacion_prueba",
	)

	_, err := repos.Usuarios.ObtenerPorIDParaActualizar(
		ctx, usuarioID,
	)
	if err != nil {
		t.Fatal(err)
	}

	cantidad, err := repos.TokensSeguridad.RevocarPorUsuarioYFinalidad(
		ctx, usuarioID, "recuperacion_prueba",
		"revocado_prueba", ahoraPrueba(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if cantidad != 2 {
		t.Fatalf("cantidad incorrecta: %d", cantidad)
	}

	for _, id := range []uint64{id1, id2, id3, id4} {
		token, err := repos.TokensSeguridad.ObtenerPorID(ctx, id)
		if err != nil {
			t.Fatal(err)
		}

		esperado := id == id1 || id == id2

		if token.EstaRevocado() != esperado {
			t.Fatalf("revocacion inesperada del token %d", id)
		}
	}
}

func TestIntegracionTokenSeguridadDatosInvalidos(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)
	ahora := ahoraPrueba()

	params := CrearTokenSeguridadParams{
		UsuarioID: &usuarioID,
		Finalidad: "prueba",
		EmitidoEn: ahora,
		VenceEn:   ahora.Add(time.Hour),
		Estado:    "vigente_prueba",
	}

	_, err := repos.TokensSeguridad.Crear(ctx, params)
	if !errors.Is(err, ErrRestriccion) {
		t.Fatal("debe rechazarse el hash vacio")
	}

	params.HashToken[0] = 1
	params.VenceEn = ahora

	_, err = repos.TokensSeguridad.Crear(ctx, params)
	if !errors.Is(err, ErrRestriccion) {
		t.Fatal("debe rechazarse el vencimiento invalido")
	}

	params.VenceEn = ahora.Add(time.Hour)
	params.UsuarioID = nil

	_, err = repos.TokensSeguridad.Crear(ctx, params)
	if !errors.Is(err, ErrRestriccion) {
		t.Fatal("debe rechazarse un token sin titular")
	}
}

func TestIntegracionTokenSeguridadSinTransaccion(t *testing.T) {
	db := abrirBasePruebas(t)
	ctx := contextoIntegracion(t)
	repos := New(db)

	_, err := repos.TokensSeguridad.ObtenerPorIDParaActualizar(ctx, 0)
	if err == nil {
		t.Fatal("el bloqueo requiere una transaccion")
	}

	err = repos.TokensSeguridad.Consumir(
		ctx, 0, "prueba", "vigente_prueba",
		"usado_prueba", ahoraPrueba(),
	)
	if err == nil {
		t.Fatal("el consumo requiere una transaccion")
	}

	err = repos.TokensSeguridad.Revocar(
		ctx, 0, "revocado_prueba", ahoraPrueba(),
	)
	if err == nil {
		t.Fatal("la revocacion requiere una transaccion")
	}

	_, err = repos.TokensSeguridad.RevocarPorUsuarioYFinalidad(
		ctx, 0, "prueba", "revocado_prueba", ahoraPrueba(),
	)
	if err == nil {
		t.Fatal("la revocacion multiple requiere una transaccion")
	}
}
