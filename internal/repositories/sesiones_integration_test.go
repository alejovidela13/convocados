//go:build integration

package repositories

import (
	"context"
	"crypto/rand"
	"errors"
	"testing"
	"time"
)

func crearSesionPrueba(
	t *testing.T,
	ctx context.Context,
	repos *Repositories,
	usuarioID uint64,
) (uint64, [32]byte) {
	t.Helper()

	var hash [32]byte

	if _, err := rand.Read(hash[:]); err != nil {
		t.Fatal(err)
	}

	ahora := ahoraPrueba()

	id, err := repos.Sesiones.Crear(ctx, CrearSesionParams{
		UsuarioID: usuarioID,
		HashToken: hash,
		Alcance:   "alcance_prueba",
		CreadoEn:  ahora,
		VenceEn:   ahora.Add(24 * time.Hour),
		Estado:    "vigente_prueba",
	})

	if err != nil {
		t.Fatal(err)
	}

	return id, hash
}

func TestIntegracionSesionCrearYConsultar(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	id, hash := crearSesionPrueba(t, ctx, repos, usuarioID)

	sesion, err := repos.Sesiones.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	if sesion.UsuarioID != usuarioID || sesion.HashToken != hash {
		t.Fatal("datos de sesion incorrectos")
	}

	sesion, err = repos.Sesiones.ObtenerPorHashToken(ctx, hash)
	if err != nil {
		t.Fatal(err)
	}

	if sesion.ID != id {
		t.Fatal("identificador incorrecto")
	}

	if sesion.RevocadoEn != nil ||
		sesion.UltimaActividadEn != nil ||
		sesion.UltimaReautenticacionEn != nil {
		t.Fatal("se esperaban campos nulos")
	}
}

func TestIntegracionSesionHashDuplicado(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	_, hash := crearSesionPrueba(t, ctx, repos, usuarioID)
	ahora := ahoraPrueba()

	_, err := repos.Sesiones.Crear(ctx, CrearSesionParams{
		UsuarioID: usuarioID,
		HashToken: hash,
		Alcance:   "alcance_prueba",
		CreadoEn:  ahora,
		VenceEn:   ahora.Add(time.Hour),
		Estado:    "vigente_prueba",
	})

	if !errors.Is(err, ErrDuplicado) {
		t.Fatalf("se esperaba ErrDuplicado: %v", err)
	}
}

func TestIntegracionSesionDatosInvalidos(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	ahora := ahoraPrueba()

	params := CrearSesionParams{
		UsuarioID: usuarioID,
		Alcance:   "alcance_prueba",
		CreadoEn:  ahora,
		VenceEn:   ahora.Add(time.Hour),
		Estado:    "vigente_prueba",
	}

	_, err := repos.Sesiones.Crear(ctx, params)
	if !errors.Is(err, ErrRestriccion) {
		t.Fatalf("se esperaba rechazo del hash vacio: %v", err)
	}

	params.HashToken[0] = 1
	params.VenceEn = ahora

	_, err = repos.Sesiones.Crear(ctx, params)
	if !errors.Is(err, ErrRestriccion) {
		t.Fatalf("se esperaba rechazo del vencimiento: %v", err)
	}
}

func TestIntegracionSesionActividad(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	id, _ := crearSesionPrueba(t, ctx, repos, usuarioID)

	sesion, err := repos.Sesiones.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	fecha := sesion.CreadoEn.Add(time.Hour)
	vencimiento := sesion.VenceEn

	for _, actividad := range []time.Time{
		fecha,
		fecha.Add(-time.Minute),
	} {
		err = repos.Sesiones.RegistrarActividad(
			ctx, id, "vigente_prueba", actividad,
		)
		if err != nil {
			t.Fatal(err)
		}
	}

	sesion, err = repos.Sesiones.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	if sesion.UltimaActividadEn == nil ||
		!sesion.UltimaActividadEn.Equal(fecha) {
		t.Fatal("la actividad no debe retroceder")
	}

	if !sesion.VenceEn.Equal(vencimiento) {
		t.Fatal("el vencimiento no debe extenderse")
	}

	err = repos.Sesiones.RegistrarActividad(
		ctx, id, "vigente_prueba", vencimiento,
	)

	if !errors.Is(err, ErrConflictoConcurrente) {
		t.Fatalf("se esperaba rechazo por vencimiento: %v", err)
	}
}

func TestIntegracionSesionReautenticacion(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	id, _ := crearSesionPrueba(t, ctx, repos, usuarioID)

	sesion, err := repos.Sesiones.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	fecha := sesion.CreadoEn.Add(time.Hour)

	for _, instante := range []time.Time{
		fecha,
		fecha.Add(-time.Minute),
	} {
		err = repos.Sesiones.RegistrarReautenticacion(
			ctx, id, "vigente_prueba", instante,
		)
		if err != nil {
			t.Fatal(err)
		}
	}

	sesion, err = repos.Sesiones.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	if sesion.UltimaReautenticacionEn == nil ||
		!sesion.UltimaReautenticacionEn.Equal(fecha) {
		t.Fatal("fecha de reautenticacion incorrecta")
	}
}

func TestIntegracionSesionRevocacion(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	id, _ := crearSesionPrueba(t, ctx, repos, usuarioID)
	fecha := ahoraPrueba().Add(time.Minute)

	err := repos.Sesiones.Revocar(
		ctx, id, "revocada_prueba", "cierre_prueba", fecha,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = repos.Sesiones.Revocar(
		ctx, id, "revocada_prueba", "otro_motivo",
		fecha.Add(time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	sesion, err := repos.Sesiones.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	if !sesion.EstaRevocada() ||
		sesion.Estado != "revocada_prueba" ||
		!sesion.RevocadoEn.Equal(fecha) ||
		sesion.MotivoRevocacion == nil ||
		*sesion.MotivoRevocacion != "cierre_prueba" {
		t.Fatal("revocacion incorrecta")
	}

	err = repos.Sesiones.RegistrarActividad(
		ctx, id, "vigente_prueba", fecha,
	)

	if !errors.Is(err, ErrConflictoConcurrente) {
		t.Fatalf("se esperaba rechazo de sesion revocada: %v", err)
	}
}

func TestIntegracionSesionListarYRevocarUsuario(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)
	otroUsuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	crearSesionPrueba(t, ctx, repos, usuarioID)
	crearSesionPrueba(t, ctx, repos, usuarioID)
	otroID, _ := crearSesionPrueba(t, ctx, repos, otroUsuarioID)

	fecha := ahoraPrueba().Add(time.Minute)

	sesiones, err := repos.Sesiones.ListarVigentesPorUsuario(
		ctx, usuarioID, "vigente_prueba", fecha,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(sesiones) != 2 {
		t.Fatal("se esperaban dos sesiones vigentes")
	}

	_, err = repos.Usuarios.ObtenerPorIDParaActualizar(
		ctx, usuarioID,
	)
	if err != nil {
		t.Fatal(err)
	}

	cantidad, err := repos.Sesiones.RevocarPorUsuario(
		ctx, usuarioID, "revocada_prueba",
		"seguridad_prueba", fecha,
	)
	if err != nil {
		t.Fatal(err)
	}

	if cantidad != 2 {
		t.Fatalf("cantidad revocada incorrecta: %d", cantidad)
	}

	sesiones, err = repos.Sesiones.ListarVigentesPorUsuario(
		ctx, usuarioID, "vigente_prueba", fecha,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(sesiones) != 0 {
		t.Fatal("no deben quedar sesiones vigentes")
	}

	otraSesion, err := repos.Sesiones.ObtenerPorID(ctx, otroID)
	if err != nil {
		t.Fatal(err)
	}

	if otraSesion.EstaRevocada() {
		t.Fatal("se revoco una sesion de otro usuario")
	}
}

func TestIntegracionSesionSinTransaccion(t *testing.T) {
	db := abrirBasePruebas(t)
	ctx := contextoIntegracion(t)

	repos := New(db)

	_, err := repos.Sesiones.ObtenerPorIDParaActualizar(ctx, 0)
	if err == nil {
		t.Fatal("el bloqueo requiere una transaccion")
	}

	err = repos.Sesiones.Revocar(
		ctx, 0, "revocada_prueba", "prueba", ahoraPrueba(),
	)
	if err == nil {
		t.Fatal("la revocacion requiere una transaccion")
	}

	err = repos.Sesiones.RegistrarReautenticacion(
		ctx, 0, "vigente_prueba", ahoraPrueba(),
	)
	if err == nil {
		t.Fatal("la reautenticacion requiere una transaccion")
	}

	_, err = repos.Sesiones.RevocarPorUsuario(
		ctx, 0, "revocada_prueba", "prueba", ahoraPrueba(),
	)
	if err == nil {
		t.Fatal("la revocacion multiple requiere una transaccion")
	}
}
