package middleware

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Comprueba la generación de identificadores únicos.
func TestRequestID(t *testing.T) {

	handler := RequestID(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		id := GetRequestID(r.Context())

		if id == "" {
			t.Error("el contexto no contiene un request ID")
		}

		if id != w.Header().Get("X-Request-ID") {
			t.Error("los identificadores no coinciden")
		}

		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	id := rec.Header().Get("X-Request-ID")

	if len(id) != 32 {
		t.Errorf("longitud inesperada del request ID: %d", len(id))
	}

	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req)

	if id == rec2.Header().Get("X-Request-ID") {
		t.Error("dos solicitudes tienen el mismo identificador")
	}
}

// Comprueba los encabezados de seguridad.
func TestSecurityHeaders(t *testing.T) {

	handler := SecurityHeaders(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	expected := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
		"Permissions-Policy":     "camera=(), microphone=(), geolocation=()",
	}

	for header, value := range expected {
		if rec.Header().Get(header) != value {
			t.Errorf("encabezado incorrecto: %s", header)
		}
	}
}

// Comprueba la recuperación ante errores inesperados.
func TestRecovery(t *testing.T) {

	logger := slog.New(
		slog.NewJSONHandler(io.Discard, nil),
	)

	handler := Recovery(logger)(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		panic("error simulado")
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf(
			"se esperaba el código 500, se obtuvo %d",
			rec.Code,
		)
	}

	if rec.Body.String() != "Error interno del servidor\n" {
		t.Error("respuesta de error inesperada")
	}
}
