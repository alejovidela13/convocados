//go:build integration

package repositories

import (
	"errors"
	"testing"
	"time"

	"github.com/alejovidela13/convocados/internal/models"
)

func TestIntegracionRolCatalogo(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	roles, err := repos.Roles.Listar(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if len(roles) != 3 {
		t.Fatalf("se esperaban tres roles: %d", len(roles))
	}

	for _, codigo := range []string{
		models.RolUsuarioRegistrado,
		models.RolAdministradorEstablecimiento,
		models.RolGestorInterno,
	} {
		rol, err := repos.Roles.ObtenerPorCodigo(ctx, codigo)
		if err != nil {
			t.Fatal(err)
		}

		porID, err := repos.Roles.ObtenerPorID(ctx, rol.ID)
		if err != nil {
			t.Fatal(err)
		}

		if porID.Codigo != codigo {
			t.Fatal("codigo de rol incorrecto")
		}
	}

	_, err = repos.Roles.ObtenerPorCodigo(
		ctx, "rol_inexistente_prueba",
	)
	if !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado: %v", err)
	}
}

func TestIntegracionAsignacionRolCrearYConsultar(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	rol, err := repos.Roles.ObtenerPorCodigo(
		ctx, models.RolUsuarioRegistrado,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = repos.Usuarios.ObtenerPorIDParaActualizar(
		ctx, usuarioID,
	)
	if err != nil {
		t.Fatal(err)
	}

	id, err := repos.AsignacionesRol.Crear(
		ctx,
		CrearAsignacionRolParams{
			UsuarioID:  usuarioID,
			RolID:      rol.ID,
			AsignadoEn: ahoraPrueba(),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	asignacion, err := repos.AsignacionesRol.ObtenerActiva(
		ctx, usuarioID, rol.ID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if asignacion.ID != id || !asignacion.EstaActiva() {
		t.Fatal("asignacion incorrecta")
	}

	if asignacion.UsuarioActivoID == nil ||
		*asignacion.UsuarioActivoID != usuarioID ||
		asignacion.RolActivoID == nil ||
		*asignacion.RolActivoID != rol.ID {
		t.Fatal("columnas generadas incorrectas")
	}

	tiene, err := repos.AsignacionesRol.TieneRolActivo(
		ctx, usuarioID, models.RolUsuarioRegistrado,
	)
	if err != nil || !tiene {
		t.Fatalf("el usuario deberia tener el rol: %v", err)
	}

	tiene, err = repos.AsignacionesRol.TieneRolActivo(
		ctx, usuarioID, models.RolGestorInterno,
	)
	if err != nil || tiene {
		t.Fatalf("el usuario no debe ser gestor: %v", err)
	}
}

func TestIntegracionAsignacionRolDuplicadoYRevocacion(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	rol, err := repos.Roles.ObtenerPorCodigo(
		ctx, models.RolUsuarioRegistrado,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = repos.Usuarios.ObtenerPorIDParaActualizar(
		ctx, usuarioID,
	)
	if err != nil {
		t.Fatal(err)
	}

	params := CrearAsignacionRolParams{
		UsuarioID:  usuarioID,
		RolID:      rol.ID,
		AsignadoEn: ahoraPrueba(),
	}

	id, err := repos.AsignacionesRol.Crear(ctx, params)
	if err != nil {
		t.Fatal(err)
	}

	_, err = repos.AsignacionesRol.Crear(ctx, params)
	if !errors.Is(err, ErrDuplicado) {
		t.Fatalf("se esperaba ErrDuplicado: %v", err)
	}

	motivo := "revocacion de prueba"
	fecha := ahoraPrueba()

	err = repos.AsignacionesRol.Revocar(
		ctx, id, "revocada_prueba", &motivo, fecha,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = repos.AsignacionesRol.Revocar(
		ctx, id, "revocada_prueba", nil,
		fecha.Add(time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	anterior, err := repos.AsignacionesRol.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	if anterior.EstaActiva() ||
		anterior.RevocadoEn == nil ||
		!anterior.RevocadoEn.Equal(fecha) ||
		anterior.Motivo == nil ||
		*anterior.Motivo != motivo ||
		anterior.UsuarioActivoID != nil ||
		anterior.RolActivoID != nil {
		t.Fatal("revocacion incorrecta")
	}

	tiene, err := repos.AsignacionesRol.TieneRolActivo(
		ctx, usuarioID, models.RolUsuarioRegistrado,
	)
	if err != nil || tiene {
		t.Fatalf("el rol deberia estar revocado: %v", err)
	}

	params.AsignadoEn = ahoraPrueba()

	nuevoID, err := repos.AsignacionesRol.Crear(ctx, params)
	if err != nil {
		t.Fatal(err)
	}

	if nuevoID == id {
		t.Fatal("debe crearse una asignacion nueva")
	}

	historial, err := repos.AsignacionesRol.ListarPorUsuario(
		ctx, usuarioID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(historial) != 2 {
		t.Fatal("deben conservarse ambas asignaciones")
	}
}

func TestIntegracionAsignacionRolSinTransaccion(t *testing.T) {
	db := abrirBasePruebas(t)
	ctx := contextoIntegracion(t)
	repos := New(db)

	_, err := repos.AsignacionesRol.Crear(
		ctx, CrearAsignacionRolParams{},
	)
	if err == nil {
		t.Fatal("asignar un rol requiere una transaccion")
	}

	_, err = repos.AsignacionesRol.ObtenerPorIDParaActualizar(
		ctx, 0,
	)
	if err == nil {
		t.Fatal("bloquear asignacion requiere una transaccion")
	}

	err = repos.AsignacionesRol.Revocar(
		ctx, 0, "revocada_prueba", nil, ahoraPrueba(),
	)
	if err == nil {
		t.Fatal("revocar un rol requiere una transaccion")
	}
}
