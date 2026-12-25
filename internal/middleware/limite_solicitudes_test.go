package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLimitadorSolicitudesVentana(t *testing.T) {
	limitador := NewLimitadorSolicitudes(
		2, time.Minute,
	)

	ahora := time.Now()

	for i := 0; i < 2; i++ {
		permitido, _ := limitador.permitir(ahora)

		if !permitido {
			t.Fatal("solicitud valida rechazada")
		}
	}

	permitido, espera := limitador.permitir(ahora)

	if permitido || espera != time.Minute {
		t.Fatal("debe alcanzarse el limite")
	}

	permitido, _ = limitador.permitir(
		ahora.Add(time.Minute),
	)

	if !permitido {
		t.Fatal("la ventana debe renovarse")
	}
}

func TestLimitadorSolicitudesHTTP(t *testing.T) {
	limitador := NewLimitadorSolicitudes(
		1, time.Minute,
	)

	handler := limitador.Proteger(
		http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			w.WriteHeader(http.StatusOK)
		}),
	)

	req := httptest.NewRequest(
		http.MethodPost, "/registro", nil,
	)

	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatal("primera solicitud rechazada")
	}

	res = httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusTooManyRequests {
		t.Fatal("se esperaba HTTP 429")
	}

	if res.Header().Get("Retry-After") == "" {
		t.Fatal("falta Retry-After")
	}
}
