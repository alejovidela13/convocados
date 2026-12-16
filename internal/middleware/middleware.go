package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
)

// Tipo privado para evitar colisiones en el contexto.
type contextKey string

const requestIDKey contextKey = "request_id"

// RequestID asigna un identificador a cada solicitud.
func RequestID(next http.Handler) http.Handler {

	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		var randomBytes [16]byte

		if _, err := rand.Read(randomBytes[:]); err != nil {
			http.Error(
				w,
				"Error interno del servidor",
				http.StatusInternalServerError,
			)
			return
		}

		id := hex.EncodeToString(randomBytes[:])

		w.Header().Set("X-Request-ID", id)

		ctx := context.WithValue(
			r.Context(),
			requestIDKey,
			id,
		)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetRequestID obtiene el identificador de una solicitud.
func GetRequestID(ctx context.Context) string {

	id, _ := ctx.Value(requestIDKey).(string)

	return id
}

// responseWriter registra el estado y tamaño de la respuesta.
type responseWriter struct {
	http.ResponseWriter
	status      int
	bytes       int
	wroteHeader bool
}

// WriteHeader registra el código HTTP.
func (rw *responseWriter) WriteHeader(status int) {

	if rw.wroteHeader {
		return
	}

	rw.ResponseWriter.WriteHeader(status)

	if status >= 100 && status < 200 {
		return
	}

	rw.status = status
	rw.wroteHeader = true
}

// Write registra la cantidad de bytes enviados.
func (rw *responseWriter) Write(data []byte) (int, error) {

	if !rw.wroteHeader {
		rw.WriteHeader(http.StatusOK)
	}

	n, err := rw.ResponseWriter.Write(data)

	rw.bytes += n

	return n, err
}

// Unwrap permite acceder al ResponseWriter original.
func (rw *responseWriter) Unwrap() http.ResponseWriter {
	return rw.ResponseWriter
}

// Logger registra las solicitudes HTTP.
func Logger(logger *slog.Logger) func(http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {

		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {

			start := time.Now()

			rw := &responseWriter{
				ResponseWriter: w,
				status:         http.StatusOK,
			}

			defer func() {

				level := slog.LevelInfo

				if rw.status >= 500 {
					level = slog.LevelError
				} else if rw.status >= 400 {
					level = slog.LevelWarn
				}

				logger.Log(
					r.Context(),
					level,
					"Solicitud HTTP",
					"request_id", GetRequestID(r.Context()),
					"metodo", r.Method,
					"ruta", r.Pattern,
					"estado", rw.status,
					"bytes", rw.bytes,
					"duracion_ms",
					time.Since(start).Milliseconds(),
				)
			}()

			next.ServeHTTP(rw, r)
		})
	}
}

// Recovery captura errores inesperados.
func Recovery(logger *slog.Logger) func(http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {

		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {

			defer func() {

				if recovered := recover(); recovered != nil {

					if recovered == http.ErrAbortHandler {
						panic(recovered)
					}

					logger.Error(
						"Error inesperado en solicitud HTTP",
						"request_id", GetRequestID(r.Context()),
						"tipo_error", fmtType(recovered),
						"stack", string(debug.Stack()),
					)

					// Si la respuesta ya comenzó, no es
					// posible reemplazarla por un error 500.
					if rw, ok := w.(*responseWriter); ok &&
						rw.wroteHeader {

						panic(http.ErrAbortHandler)
					}

					w.Header().Del("Content-Length")
					w.Header().Set("Cache-Control", "no-store")

					http.Error(
						w,
						"Error interno del servidor",
						http.StatusInternalServerError,
					)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

// fmtType identifica la categoría del error sin registrar
// directamente su contenido, que podría incluir datos sensibles.
func fmtType(value any) string {

	switch value.(type) {
	case error:
		return "error"
	case string:
		return "string"
	default:
		return "panic"
	}
}

// SecurityHeaders agrega encabezados básicos de seguridad.
func SecurityHeaders(next http.Handler) http.Handler {

	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		w.Header().Set(
			"X-Content-Type-Options",
			"nosniff",
		)

		w.Header().Set(
			"X-Frame-Options",
			"DENY",
		)

		w.Header().Set(
			"Referrer-Policy",
			"strict-origin-when-cross-origin",
		)

		w.Header().Set(
			"Permissions-Policy",
			"camera=(), microphone=(), geolocation=()",
		)

		next.ServeHTTP(w, r)
	})
}
