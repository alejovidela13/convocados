//go:build integration

package repositories

import (
	"context"
	"errors"
	"testing"
	"time"
)

// crearMetodoContrasenaPrueba registra un metodo
// de contrasena con datos exclusivamente ficticios.
func crearMetodoContrasenaPrueba(
	t *testing.T,
	ctx context.Context,
	repos *Repositories,
	usuarioID uint64,
) uint64 {

	t.Helper()

	hash := "hash-ficticio-prueba"

	id, err := repos.MetodosAutenticacion.Crear(
		ctx,
		CrearMetodoAutenticacionParams{
			UsuarioID:      usuarioID,
			Tipo:           "contrasena_prueba",
			Estado:         "estado_prueba",
			HashContrasena: &hash,
			VinculadoEn:    ahoraPrueba(),
		},
	)

	if err != nil {
		t.Fatalf("crear metodo de contrasena: %v", err)
	}

	if id == 0 {
		t.Fatal("identificador de metodo invalido")
	}

	return id
}

// crearMetodoExternoPrueba registra una identidad
// externa ficticia sin comunicarse con Google.
func crearMetodoExternoPrueba(
	t *testing.T,
	ctx context.Context,
	repos *Repositories,
	usuarioID uint64,
) (uint64, string, string) {

	t.Helper()

	proveedor := "proveedor_prueba"
	identificador := emailPrueba(t)

	id, err := repos.MetodosAutenticacion.Crear(
		ctx,
		CrearMetodoAutenticacionParams{
			UsuarioID:              usuarioID,
			Tipo:                   "externo_prueba",
			Estado:                 "estado_prueba",
			IdentificadorProveedor: &identificador,
			Proveedor:              &proveedor,
			VinculadoEn:            ahoraPrueba(),
		},
	)

	if err != nil {
		t.Fatalf("crear metodo externo: %v", err)
	}

	if id == 0 {
		t.Fatal("identificador de metodo invalido")
	}

	return id, proveedor, identificador
}

func TestIntegracionMetodoAutenticacionContrasena(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	id := crearMetodoContrasenaPrueba(
		t,
		ctx,
		repos,
		usuarioID,
	)

	metodo, err := repos.MetodosAutenticacion.ObtenerPorID(
		ctx,
		id,
	)
	if err != nil {
		t.Fatalf("obtener metodo: %v", err)
	}

	if metodo.ID != id || metodo.UsuarioID != usuarioID {
		t.Fatal("los identificadores no coinciden")
	}

	if !metodo.TieneContrasena() {
		t.Fatal("el metodo deberia contener una contrasena")
	}

	if *metodo.HashContrasena != "hash-ficticio-prueba" {
		t.Fatal("el hash recuperado no coincide")
	}

	if metodo.Tipo != "contrasena_prueba" ||
		metodo.Estado != "estado_prueba" {

		t.Fatal("el tipo o estado no coincide")
	}

	if metodo.Proveedor != nil ||
		metodo.IdentificadorProveedor != nil ||
		metodo.UltimoUsoEn != nil {

		t.Fatal("se esperaban campos opcionales nulos")
	}

	if metodo.VinculadoEn.IsZero() {
		t.Fatal("falta la fecha de vinculacion")
	}
}

func TestIntegracionMetodoAutenticacionExterno(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	id, proveedor, identificador := crearMetodoExternoPrueba(
		t,
		ctx,
		repos,
		usuarioID,
	)

	metodo, err := repos.MetodosAutenticacion.ObtenerPorProveedor(
		ctx,
		proveedor,
		identificador,
	)
	if err != nil {
		t.Fatalf("obtener metodo externo: %v", err)
	}

	if metodo.ID != id || metodo.UsuarioID != usuarioID {
		t.Fatal("la identidad externa no coincide")
	}

	if !metodo.TieneProveedorExterno() {
		t.Fatal("falta la identidad del proveedor")
	}

	if metodo.HashContrasena != nil {
		t.Fatal("el metodo externo no debe contener un hash")
	}

	if *metodo.Proveedor != proveedor ||
		*metodo.IdentificadorProveedor != identificador {

		t.Fatal("los datos del proveedor no coinciden")
	}

	// La busqueda debe respetar las diferencias
	// entre mayusculas y minusculas del identificador.
	identificadorDistinto := "P" + identificador[1:]

	_, err = repos.MetodosAutenticacion.ObtenerPorProveedor(
		ctx,
		proveedor,
		identificadorDistinto,
	)

	if !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf(
			"se esperaba ErrNoEncontrado para otra identidad: %v",
			err,
		)
	}
}

func TestIntegracionMetodoAutenticacionListar(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)
	otroUsuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	idContrasena := crearMetodoContrasenaPrueba(
		t,
		ctx,
		repos,
		usuarioID,
	)

	idExterno, _, _ := crearMetodoExternoPrueba(
		t,
		ctx,
		repos,
		usuarioID,
	)

	metodos, err := repos.MetodosAutenticacion.ListarPorUsuario(
		ctx,
		usuarioID,
	)
	if err != nil {
		t.Fatalf("listar metodos: %v", err)
	}

	if len(metodos) != 2 {
		t.Fatalf("se esperaban 2 metodos, obtenidos: %d", len(metodos))
	}

	if metodos[0].ID != idContrasena ||
		metodos[1].ID != idExterno {

		t.Fatal("los metodos recuperados no coinciden")
	}

	metodos, err = repos.MetodosAutenticacion.ListarPorUsuario(
		ctx,
		otroUsuarioID,
	)
	if err != nil {
		t.Fatalf("listar metodos de otra cuenta: %v", err)
	}

	if len(metodos) != 0 {
		t.Fatal("la otra cuenta no deberia tener metodos")
	}
}

func TestIntegracionMetodoAutenticacionProveedorDuplicado(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)
	otroUsuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	_, proveedor, identificador := crearMetodoExternoPrueba(
		t,
		ctx,
		repos,
		usuarioID,
	)

	_, err := repos.MetodosAutenticacion.Crear(
		ctx,
		CrearMetodoAutenticacionParams{
			UsuarioID:              otroUsuarioID,
			Tipo:                   "externo_prueba",
			Estado:                 "estado_prueba",
			IdentificadorProveedor: &identificador,
			Proveedor:              &proveedor,
			VinculadoEn:            ahoraPrueba(),
		},
	)

	if !errors.Is(err, ErrDuplicado) {
		t.Fatalf("se esperaba ErrDuplicado: %v", err)
	}
}

func TestIntegracionMetodoAutenticacionActualizarContrasena(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	id := crearMetodoContrasenaPrueba(
		t,
		ctx,
		repos,
		usuarioID,
	)

	_, err := repos.Usuarios.ObtenerPorIDParaActualizar(
		ctx,
		usuarioID,
	)
	if err != nil {
		t.Fatalf("bloquear usuario: %v", err)
	}

	_, err = repos.MetodosAutenticacion.ObtenerPorIDParaActualizar(
		ctx,
		id,
	)
	if err != nil {
		t.Fatalf("bloquear metodo: %v", err)
	}

	hashNuevo := "nuevo-hash-ficticio-prueba"

	err = repos.MetodosAutenticacion.ActualizarHashContrasena(
		ctx,
		id,
		hashNuevo,
	)
	if err != nil {
		t.Fatalf("actualizar contrasena: %v", err)
	}

	metodo, err := repos.MetodosAutenticacion.ObtenerPorID(
		ctx,
		id,
	)
	if err != nil {
		t.Fatalf("obtener metodo actualizado: %v", err)
	}

	if metodo.HashContrasena == nil ||
		*metodo.HashContrasena != hashNuevo {

		t.Fatal("el hash no fue actualizado")
	}

	// Repetir el mismo valor debe ser una operacion valida.
	err = repos.MetodosAutenticacion.ActualizarHashContrasena(
		ctx,
		id,
		hashNuevo,
	)
	if err != nil {
		t.Fatalf("conservar el mismo hash: %v", err)
	}

	err = repos.MetodosAutenticacion.ActualizarHashContrasena(
		ctx,
		id,
		"",
	)

	if err == nil {
		t.Fatal("no debe aceptarse un hash vacio")
	}
}

func TestIntegracionMetodoAutenticacionContrasenaEnExterno(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	id, _, _ := crearMetodoExternoPrueba(
		t,
		ctx,
		repos,
		usuarioID,
	)

	err := repos.MetodosAutenticacion.ActualizarHashContrasena(
		ctx,
		id,
		"hash-ficticio-prueba",
	)

	if !errors.Is(err, ErrRestriccion) {
		t.Fatalf("se esperaba ErrRestriccion: %v", err)
	}

	metodo, err := repos.MetodosAutenticacion.ObtenerPorID(
		ctx,
		id,
	)
	if err != nil {
		t.Fatalf("obtener metodo externo: %v", err)
	}

	if metodo.HashContrasena != nil {
		t.Fatal("el metodo externo no debe contener un hash")
	}
}

func TestIntegracionMetodoAutenticacionActualizarEstado(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	id := crearMetodoContrasenaPrueba(
		t,
		ctx,
		repos,
		usuarioID,
	)

	err := repos.MetodosAutenticacion.ActualizarEstado(
		ctx,
		id,
		"nuevo_estado_prueba",
	)
	if err != nil {
		t.Fatalf("actualizar estado: %v", err)
	}

	metodo, err := repos.MetodosAutenticacion.ObtenerPorID(
		ctx,
		id,
	)
	if err != nil {
		t.Fatalf("obtener metodo: %v", err)
	}

	if metodo.Estado != "nuevo_estado_prueba" {
		t.Fatal("el estado no fue actualizado")
	}

	err = repos.MetodosAutenticacion.ActualizarEstado(
		ctx,
		id,
		"nuevo_estado_prueba",
	)
	if err != nil {
		t.Fatalf("conservar el mismo estado: %v", err)
	}
}

func TestIntegracionMetodoAutenticacionUltimoUso(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	id := crearMetodoContrasenaPrueba(
		t,
		ctx,
		repos,
		usuarioID,
	)

	fecha := ahoraPrueba()

	err := repos.MetodosAutenticacion.RegistrarUltimoUso(
		ctx,
		id,
		fecha,
	)
	if err != nil {
		t.Fatalf("registrar ultimo uso: %v", err)
	}

	err = repos.MetodosAutenticacion.RegistrarUltimoUso(
		ctx,
		id,
		fecha.Add(-time.Hour),
	)
	if err != nil {
		t.Fatalf("registrar uso anterior: %v", err)
	}

	metodo, err := repos.MetodosAutenticacion.ObtenerPorID(
		ctx,
		id,
	)
	if err != nil {
		t.Fatalf("obtener metodo: %v", err)
	}

	if metodo.UltimoUsoEn == nil ||
		!metodo.UltimoUsoEn.Equal(fecha) {

		t.Fatal("la fecha de ultimo uso no debe retroceder")
	}

	fechaNueva := fecha.Add(time.Hour)

	err = repos.MetodosAutenticacion.RegistrarUltimoUso(
		ctx,
		id,
		fechaNueva,
	)
	if err != nil {
		t.Fatalf("registrar uso posterior: %v", err)
	}

	metodo, err = repos.MetodosAutenticacion.ObtenerPorID(
		ctx,
		id,
	)
	if err != nil {
		t.Fatalf("obtener metodo actualizado: %v", err)
	}

	if metodo.UltimoUsoEn == nil ||
		!metodo.UltimoUsoEn.Equal(fechaNueva) {

		t.Fatal("la fecha de ultimo uso no fue actualizada")
	}
}

func TestIntegracionMetodoAutenticacionSinTransaccion(t *testing.T) {
	db := abrirBasePruebas(t)
	ctx := contextoIntegracion(t)

	store := NewStore(db)

	_, err := store.MetodosAutenticacion.ObtenerPorIDParaActualizar(
		ctx,
		0,
	)
	if err == nil {
		t.Fatal("el bloqueo debe requerir una transaccion")
	}

	err = store.MetodosAutenticacion.ActualizarHashContrasena(
		ctx,
		0,
		"hash-ficticio-prueba",
	)
	if err == nil {
		t.Fatal("actualizar contrasena debe requerir una transaccion")
	}

	err = store.MetodosAutenticacion.ActualizarEstado(
		ctx,
		0,
		"estado_prueba",
	)
	if err == nil {
		t.Fatal("actualizar estado debe requerir una transaccion")
	}
}

func TestIntegracionMetodoAutenticacionNoEncontrado(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	_, err := repos.MetodosAutenticacion.ObtenerPorID(
		ctx,
		0,
	)

	if !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado: %v", err)
	}

	err = repos.MetodosAutenticacion.ActualizarEstado(
		ctx,
		0,
		"estado_prueba",
	)

	if !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado al actualizar: %v", err)
	}

	err = repos.MetodosAutenticacion.RegistrarUltimoUso(
		ctx,
		0,
		ahoraPrueba(),
	)

	if !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado al registrar uso: %v", err)
	}

	err = repos.MetodosAutenticacion.ActualizarHashContrasena(
		ctx,
		0,
		"hash-ficticio-prueba",
	)

	if !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("se esperaba ErrNoEncontrado al cambiar hash: %v", err)
	}
}
