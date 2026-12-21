package routes

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/alejovidela13/convocados/internal/render"
)

// New configura las rutas HTTP de la aplicación.
func New(
	db *sql.DB,
	logger *slog.Logger,
	renderer *render.Renderer,
	appName string,
) http.Handler {

	mux := http.NewServeMux()

	// Página de inicio pública.
	mux.HandleFunc("GET /{$}", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		err := renderer.Render(
			w,
			http.StatusOK,
			"home",
			render.PageData{
				Title:   "Inicio",
				AppName: appName,
			},
		)

		if err != nil {
			logger.Error(
				"Error al renderizar la página de inicio",
				"error", err,
			)
		}
	})

	// Archivos estáticos: CSS, JavaScript e imágenes.
	mux.Handle(
		"GET /static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.Dir("web/static")),
		),
	)

	// Comprobación de disponibilidad del servidor.
	mux.HandleFunc("GET /healthz", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		writeJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
		})
	})

	// Comprobación de disponibilidad de MySQL.
	mux.HandleFunc("GET /readyz", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		ctx, cancel := context.WithTimeout(
			r.Context(),
			2*time.Second,
		)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			logger.Warn("Base de datos no disponible")

			writeJSON(
				w,
				http.StatusServiceUnavailable,
				map[string]string{
					"status":   "unavailable",
					"database": "disconnected",
				},
			)
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"status":   "ready",
			"database": "connected",
		})
	})

	// Punto de entrada de la API REST.
	mux.HandleFunc("GET /api/v1", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		writeJSON(w, http.StatusOK, map[string]string{
			"name":    "Convocados API",
			"version": "v1",
		})
	})

	return mux
}

// writeJSON genera una respuesta HTTP en formato JSON.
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
