//go:build integration

package repositories

import (
	"context"
	"errors"
	"testing"
	"time"
)

// contextoIntegracion crea un contexto limitado
// para las operaciones de cada prueba.
func contextoIntegracion(t *testing.T) context.Context {
	t.Helper()

	ctx, cancelar := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)

	t.Cleanup(cancelar)

	return ctx
}

// limpiarUsuarioConfirmado elimina exclusivamente
// los registros ficticios creados por una prueba.
func limpiarUsuarioConfirmado(
	t *testing.T,
	store *Store,
	usuarioID uint64,
	email string,
) {

	t.Helper()

	t.Cleanup(func() {
		ctx, cancelar := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancelar()

		err := store.WithinTransaction(
			ctx,
			nil,
			func(repos *Repositories) error {

				_, err := repos.db.ExecContext(
					ctx,
					`DELETE FROM jugadores
					 WHERE usuario_id = ?
					 AND EXISTS (
						SELECT 1
						FROM usuarios
						WHERE id = ?
						AND email = ?
					 )`,
					usuarioID,
					usuarioID,
					email,
				)
				if err != nil {
					return err
				}

				_, err = repos.db.ExecContext(
					ctx,
					`DELETE FROM usuarios
					 WHERE id = ? AND email = ?`,
					usuarioID,
					email,
				)

				return err
			},
		)

		if err != nil {
			t.Errorf("limpiar registros de prueba: %v", err)
		}
	})
}

func TestIntegracionTransaccionCommit(t *testing.T) {
	db := abrirBasePruebas(t)
	ctx := contextoIntegracion(t)

	store := NewStore(db)

	var usuarioID uint64
	var jugadorID uint64
	var email string

	err := store.WithinTransaction(
		ctx,
		nil,
		func(repos *Repositories) error {

			usuarioID, email = crearUsuarioPrueba(
				t,
				ctx,
				repos,
			)

			limpiarUsuarioConfirmado(
				t,
				store,
				usuarioID,
				email,
			)

			jugadorID, _ = crearJugadorPrueba(
				t,
				ctx,
				repos,
				&usuarioID,
			)

			return nil
		},
	)

	if err != nil {
		t.Fatalf("confirmar transaccion: %v", err)
	}

	usuario, err := store.Usuarios.ObtenerPorID(
		ctx,
		usuarioID,
	)
	if err != nil {
		t.Fatalf("recuperar usuario confirmado: %v", err)
	}

	if usuario.ID != usuarioID {
		t.Fatal("el usuario confirmado no coincide")
	}

	jugador, err := store.Jugadores.ObtenerPorUsuarioID(
		ctx,
		usuarioID,
	)
	if err != nil {
		t.Fatalf("recuperar jugador confirmado: %v", err)
	}

	if jugador.ID != jugadorID {
		t.Fatal("el jugador confirmado no coincide")
	}
}

func TestIntegracionTransaccionRollback(t *testing.T) {
	db := abrirBasePruebas(t)
	ctx := contextoIntegracion(t)

	store := NewStore(db)

	errorEsperado := errors.New("error intencional")

	var usuarioID uint64
	var jugadorID uint64
	var email string

	err := store.WithinTransaction(
		ctx,
		nil,
		func(repos *Repositories) error {

			usuarioID, email = crearUsuarioPrueba(
				t,
				ctx,
				repos,
			)

			limpiarUsuarioConfirmado(
				t,
				store,
				usuarioID,
				email,
			)

			jugadorID, _ = crearJugadorPrueba(
				t,
				ctx,
				repos,
				&usuarioID,
			)

			return errorEsperado
		},
	)

	if !errors.Is(err, errorEsperado) {
		t.Fatalf("no se conservo el error original: %v", err)
	}

	_, err = store.Usuarios.ObtenerPorID(
		ctx,
		usuarioID,
	)

	if !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("el usuario debio revertirse: %v", err)
	}

	_, err = store.Jugadores.ObtenerPorID(
		ctx,
		jugadorID,
	)

	if !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("el jugador debio revertirse: %v", err)
	}
}

func TestIntegracionTransaccionRollbackPorPanic(t *testing.T) {
	db := abrirBasePruebas(t)
	ctx := contextoIntegracion(t)

	store := NewStore(db)

	var usuarioID uint64
	var email string

	const panicEsperado = "panic intencional de prueba"

	var recuperado any

	func() {
		defer func() {
			recuperado = recover()
		}()

		_ = store.WithinTransaction(
			ctx,
			nil,
			func(repos *Repositories) error {

				usuarioID, email = crearUsuarioPrueba(
					t,
					ctx,
					repos,
				)

				limpiarUsuarioConfirmado(
					t,
					store,
					usuarioID,
					email,
				)

				panic(panicEsperado)
			},
		)
	}()

	if recuperado != panicEsperado {
		t.Fatalf("panic inesperado: %v", recuperado)
	}

	_, err := store.Usuarios.ObtenerPorID(
		ctx,
		usuarioID,
	)

	if !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("el usuario debio revertirse: %v", err)
	}
}

func TestIntegracionIntegridadReferencialJugador(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	// No puede existir un ID autogenerado igual a cero.
	usuarioInexistente := uint64(0)

	_, err := repos.Jugadores.Crear(
		ctx,
		CrearJugadorParams{
			UsuarioID:            &usuarioInexistente,
			NombreCompleto:       "Jugador de prueba",
			TelefonoNormalizado:  telefonoPrueba(t),
			EstadoIdentidad:      "identidad_prueba",
			MayoriaEdadDeclarada: true,
			CreadoEn:             ahoraPrueba(),
		},
	)

	if !errors.Is(err, ErrIntegridadReferencial) {
		t.Fatalf(
			"se esperaba ErrIntegridadReferencial: %v",
			err,
		)
	}
}

func TestIntegracionBloqueoSinTransaccion(t *testing.T) {
	db := abrirBasePruebas(t)
	ctx := contextoIntegracion(t)

	store := NewStore(db)

	_, err := store.Usuarios.ObtenerPorIDParaActualizar(
		ctx,
		1,
	)

	if err == nil {
		t.Fatal("se esperaba rechazo del bloqueo de usuario")
	}

	_, err = store.Jugadores.ObtenerPorIDParaActualizar(
		ctx,
		1,
	)

	if err == nil {
		t.Fatal("se esperaba rechazo del bloqueo de jugador")
	}
}

func TestIntegracionVinculacionSinTransaccion(t *testing.T) {
	db := abrirBasePruebas(t)
	ctx := contextoIntegracion(t)

	store := NewStore(db)

	err := store.Jugadores.VincularUsuario(
		ctx,
		1,
		1,
		"vinculado_prueba",
	)

	if err == nil {
		t.Fatal("se esperaba rechazo de la vinculacion")
	}
}

func TestIntegracionBloqueoConcurrenteUsuario(t *testing.T) {
	db := abrirBasePruebas(t)
	ctx := contextoIntegracion(t)

	store := NewStore(db)

	usuarioID, email := crearUsuarioPrueba(
		t,
		ctx,
		store.Repositories,
	)

	limpiarUsuarioConfirmado(
		t,
		store,
		usuarioID,
		email,
	)

	// Primera transaccion: obtiene el bloqueo.
	txA, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("iniciar transaccion A: %v", err)
	}
	defer txA.Rollback()

	reposA := New(txA)

	_, err = reposA.Usuarios.ObtenerPorIDParaActualizar(
		ctx,
		usuarioID,
	)
	if err != nil {
		t.Fatalf("bloquear usuario en A: %v", err)
	}

	// Segunda transaccion: utiliza otra conexion.
	txB, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("iniciar transaccion B: %v", err)
	}
	defer txB.Rollback()

	reposB := New(txB)

	// NOWAIT comprueba que el bloqueo no esta
	// disponible sin depender de esperas artificiales.
	var id uint64

	err = txB.QueryRowContext(
		ctx,
		`SELECT id
		 FROM usuarios
		 WHERE id = ?
		 FOR UPDATE NOWAIT`,
		usuarioID,
	).Scan(&id)

	if err == nil {
		t.Fatal("B obtuvo un bloqueo retenido por A")
	}

	// MySQL 3572: el registro esta bloqueado
	// y NOWAIT impide esperar su liberacion.
	if !esErrorBloqueoNowait(err) {
		t.Fatalf("error de bloqueo inesperado: %v", err)
	}

	if err := txA.Commit(); err != nil {
		t.Fatalf("confirmar transaccion A: %v", err)
	}

	// Una vez liberado el bloqueo, B puede continuar.
	usuario, err := reposB.Usuarios.ObtenerPorIDParaActualizar(
		ctx,
		usuarioID,
	)
	if err != nil {
		t.Fatalf("obtener bloqueo despues de A: %v", err)
	}

	if usuario.ID != usuarioID {
		t.Fatal("el usuario bloqueado no coincide")
	}

	if err := txB.Commit(); err != nil {
		t.Fatalf("confirmar transaccion B: %v", err)
	}
}
