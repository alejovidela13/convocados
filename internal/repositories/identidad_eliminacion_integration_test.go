//go:build integration

package repositories

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func TestIntegracionAcreditacionIdentidadResolver(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)
	jugadorID, _ := crearJugadorPrueba(t, ctx, repos, nil)

	id, err := repos.AcreditacionesIdentidad.Crear(
		ctx,
		CrearAcreditacionIdentidadParams{
			UsuarioID:  usuarioID,
			JugadorID:  jugadorID,
			Finalidad:  "vinculacion_prueba",
			IniciadoEn: ahoraPrueba(),
			Estado:     "pendiente_prueba",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	acreditacion, err :=
		repos.AcreditacionesIdentidad.ObtenerPorIDParaActualizar(
			ctx, id,
		)
	if err != nil {
		t.Fatal(err)
	}

	if acreditacion.EstaResuelta() ||
		acreditacion.UsuarioID != usuarioID ||
		acreditacion.JugadorID != jugadorID {
		t.Fatal("acreditacion inicial incorrecta")
	}

	params := ResolverAcreditacionIdentidadParams{
		ID:              id,
		EstadoEsperado:  "pendiente_prueba",
		EstadoFinal:     "resuelta_prueba",
		Metodo:          "metodo_prueba",
		Resultado:       "aprobada_prueba",
		ResueltoEn:      ahoraPrueba(),
		EvidenciaMinima: json.RawMessage(`{"prueba":true}`),
	}

	err = repos.AcreditacionesIdentidad.Resolver(ctx, params)
	if err != nil {
		t.Fatal(err)
	}

	acreditacion, err =
		repos.AcreditacionesIdentidad.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	if !acreditacion.EstaResuelta() ||
		!acreditacion.TieneEvidencia() ||
		acreditacion.Resultado == nil ||
		*acreditacion.Resultado != params.Resultado {
		t.Fatal("resolucion incorrecta")
	}

	err = repos.AcreditacionesIdentidad.Resolver(ctx, params)
	if !errors.Is(err, ErrConflictoConcurrente) {
		t.Fatalf("se esperaba rechazo de segunda resolucion: %v", err)
	}

	historial, err :=
		repos.AcreditacionesIdentidad.ListarPorUsuario(
			ctx, usuarioID,
		)
	if err != nil {
		t.Fatal(err)
	}

	if len(historial) != 1 || historial[0].ID != id {
		t.Fatal("historial incorrecto")
	}

	jugador, err := repos.Jugadores.ObtenerPorID(ctx, jugadorID)
	if err != nil {
		t.Fatal(err)
	}

	if jugador.UsuarioID != nil {
		t.Fatal("resolver no debe vincular automaticamente")
	}
}

func TestIntegracionAcreditacionIdentidadEvidenciaInvalida(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)

	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)
	jugadorID, _ := crearJugadorPrueba(t, ctx, repos, nil)

	id, err := repos.AcreditacionesIdentidad.Crear(
		ctx,
		CrearAcreditacionIdentidadParams{
			UsuarioID:  usuarioID,
			JugadorID:  jugadorID,
			Finalidad:  "vinculacion_prueba",
			IniciadoEn: ahoraPrueba(),
			Estado:     "pendiente_prueba",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	err = repos.AcreditacionesIdentidad.Resolver(
		ctx,
		ResolverAcreditacionIdentidadParams{
			ID:              id,
			EstadoEsperado:  "pendiente_prueba",
			EstadoFinal:     "resuelta_prueba",
			Metodo:          "metodo_prueba",
			Resultado:       "resultado_prueba",
			ResueltoEn:      ahoraPrueba(),
			EvidenciaMinima: json.RawMessage(`{invalido`),
		},
	)

	if !errors.Is(err, ErrRestriccion) {
		t.Fatalf("se esperaba rechazo del JSON: %v", err)
	}

	acreditacion, err :=
		repos.AcreditacionesIdentidad.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	if acreditacion.EstaResuelta() {
		t.Fatal("la acreditacion no debe estar resuelta")
	}
}

func TestIntegracionSolicitudEliminacionDesistimiento(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	ahora := ahoraPrueba()

	params := CrearSolicitudEliminacionParams{
		UsuarioID:      usuarioID,
		SolicitadoEn:   ahora,
		LimiteEn:       ahora.Add(30 * 24 * time.Hour),
		EstadoAnterior: "estado_prueba",
	}

	id, err := repos.SolicitudesEliminacion.Crear(ctx, params)
	if err != nil {
		t.Fatal(err)
	}

	_, err = repos.SolicitudesEliminacion.Crear(ctx, params)
	if !errors.Is(err, ErrDuplicado) {
		t.Fatalf("se esperaba ErrDuplicado: %v", err)
	}

	solicitud, err :=
		repos.SolicitudesEliminacion.ObtenerPendientePorUsuario(
			ctx, usuarioID,
		)
	if err != nil {
		t.Fatal(err)
	}

	if solicitud.ID != id || !solicitud.EstaPendiente() {
		t.Fatal("solicitud pendiente incorrecta")
	}

	err = repos.SolicitudesEliminacion.MarcarEjecutada(
		ctx, id, "ejecutada_prueba", nil, ahora,
	)
	if !errors.Is(err, ErrConflictoConcurrente) {
		t.Fatalf("se esperaba rechazo de ejecucion anticipada: %v", err)
	}

	err = repos.SolicitudesEliminacion.Desistir(
		ctx, id, "desistida_prueba", ahora.Add(time.Hour),
	)
	if err != nil {
		t.Fatal(err)
	}

	solicitud, err =
		repos.SolicitudesEliminacion.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	if !solicitud.FueDesistida() ||
		solicitud.EstaPendiente() ||
		solicitud.UsuarioPendienteID != nil {
		t.Fatal("desistimiento incorrecto")
	}

	_, err =
		repos.SolicitudesEliminacion.ObtenerPendientePorUsuario(
			ctx, usuarioID,
		)
	if !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("no debe existir solicitud pendiente: %v", err)
	}

	params.SolicitadoEn = ahora.Add(2 * time.Hour)
	params.LimiteEn = params.SolicitadoEn.Add(30 * 24 * time.Hour)

	_, err = repos.SolicitudesEliminacion.Crear(ctx, params)
	if err != nil {
		t.Fatal(err)
	}
}

func TestIntegracionSolicitudEliminacionVencimiento(t *testing.T) {
	ctx, repos := iniciarTransaccionPrueba(t)
	usuarioID, _ := crearUsuarioPrueba(t, ctx, repos)

	ahora := ahoraPrueba()
	limite := ahora.Add(30 * 24 * time.Hour)

	id, err := repos.SolicitudesEliminacion.Crear(
		ctx,
		CrearSolicitudEliminacionParams{
			UsuarioID:      usuarioID,
			SolicitadoEn:   ahora,
			LimiteEn:       limite,
			EstadoAnterior: "estado_prueba",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	solicitud, err :=
		repos.SolicitudesEliminacion.ObtenerPorIDParaActualizar(
			ctx, id,
		)
	if err != nil {
		t.Fatal(err)
	}

	if !solicitud.PlazoCumplido(limite) {
		t.Fatal("el plazo deberia estar cumplido")
	}

	err = repos.SolicitudesEliminacion.Desistir(
		ctx, id, "desistida_prueba", limite,
	)
	if !errors.Is(err, ErrConflictoConcurrente) {
		t.Fatalf("se esperaba rechazo por plazo cumplido: %v", err)
	}

	pendientes, err :=
		repos.SolicitudesEliminacion.ListarPendientesVencidas(
			ctx, limite, 100,
		)
	if err != nil {
		t.Fatal(err)
	}

	encontrada := false

	for _, pendiente := range pendientes {
		if pendiente.ID == id {
			encontrada = true
		}
	}

	if !encontrada {
		t.Fatal("falta la solicitud vencida")
	}

	motivo := "conservacion ficticia de prueba"

	err = repos.SolicitudesEliminacion.MarcarEjecutada(
		ctx, id, "ejecutada_prueba", &motivo, limite,
	)
	if err != nil {
		t.Fatal(err)
	}

	solicitud, err =
		repos.SolicitudesEliminacion.ObtenerPorID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	if !solicitud.FueEjecutada() ||
		solicitud.EstaPendiente() ||
		solicitud.UsuarioPendienteID != nil ||
		solicitud.ConservacionExcepcional == nil ||
		*solicitud.ConservacionExcepcional != motivo {
		t.Fatal("ejecucion incorrecta")
	}

	err = repos.SolicitudesEliminacion.MarcarEjecutada(
		ctx, id, "ejecutada_prueba", nil, limite,
	)
	if !errors.Is(err, ErrConflictoConcurrente) {
		t.Fatalf("se esperaba rechazo de segunda ejecucion: %v", err)
	}
}

func TestIntegracionIdentidadEliminacionSinTransaccion(t *testing.T) {
	db := abrirBasePruebas(t)
	ctx := contextoIntegracion(t)
	repos := New(db)

	_, err := repos.AcreditacionesIdentidad.Crear(
		ctx, CrearAcreditacionIdentidadParams{},
	)
	if err == nil {
		t.Fatal("crear acreditacion requiere transaccion")
	}

	_, err = repos.AcreditacionesIdentidad.ObtenerPorIDParaActualizar(
		ctx, 0,
	)
	if err == nil {
		t.Fatal("bloquear acreditacion requiere transaccion")
	}

	err = repos.AcreditacionesIdentidad.Resolver(
		ctx, ResolverAcreditacionIdentidadParams{},
	)
	if err == nil {
		t.Fatal("resolver acreditacion requiere transaccion")
	}

	_, err = repos.SolicitudesEliminacion.Crear(
		ctx, CrearSolicitudEliminacionParams{},
	)
	if err == nil {
		t.Fatal("crear solicitud requiere transaccion")
	}

	_, err = repos.SolicitudesEliminacion.ObtenerPorIDParaActualizar(
		ctx, 0,
	)
	if err == nil {
		t.Fatal("bloquear solicitud requiere transaccion")
	}

	err = repos.SolicitudesEliminacion.Desistir(
		ctx, 0, "desistida_prueba", ahoraPrueba(),
	)
	if err == nil {
		t.Fatal("desistir requiere transaccion")
	}

	err = repos.SolicitudesEliminacion.MarcarEjecutada(
		ctx, 0, "ejecutada_prueba", nil, ahoraPrueba(),
	)
	if err == nil {
		t.Fatal("ejecutar solicitud requiere transaccion")
	}
}
