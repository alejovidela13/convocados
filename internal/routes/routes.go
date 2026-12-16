package routes

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// New configura las rutas HTTP de Convocados.
func New(db *sql.DB, logger *slog.Logger) http.Handler {

	mux := http.NewServeMux()

	// Página inicial provisional.
	mux.HandleFunc("GET /{$}", home)

	// Estado del servidor HTTP.
	mux.HandleFunc("GET /healthz", health)

	// Disponibilidad de la base de datos.
	mux.HandleFunc("GET /readyz", readiness(db, logger))

	// Información de la API REST.
	mux.HandleFunc("GET /api/v1", apiInfo)

	return mux
}

// home responde a la página principal.
func home(w http.ResponseWriter, r *http.Request) {

	w.Header().Set(
		"Content-Type",
		"text/plain; charset=utf-8",
	)

	fmt.Fprintln(w, "Convocados está funcionando correctamente.")
}

// health verifica que el servidor HTTP responda.
func health(w http.ResponseWriter, r *http.Request) {

	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

// readiness verifica la conexión con MySQL.
func readiness(
	db *sql.DB,
	logger *slog.Logger,
) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		ctx, cancel := context.WithTimeout(
			r.Context(),
			2*time.Second,
		)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {

			logger.Warn(
				"MySQL no está disponible",
				"error", err,
			)

			writeJSON(
				w,
				http.StatusServiceUnavailable,
				map[string]string{
					"status": "unavailable",
				},
			)

			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"status":   "ready",
			"database": "connected",
		})
	}
}

// apiInfo devuelve información básica de la API.
func apiInfo(w http.ResponseWriter, r *http.Request) {

	writeJSON(w, http.StatusOK, map[string]string{
		"name":    "Convocados API",
		"version": "v1",
	})
}

// writeJSON genera respuestas en formato JSON.
func writeJSON(
	w http.ResponseWriter,
	status int,
	data any,
) {

	w.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	w.Header().Set("Cache-Control", "no-store")

	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(data)
}
