package middleware

import (
	"net/http"
)

// ProteccionOrigen bloquea solicitudes inseguras
// procedentes de otros origenes.
func ProteccionOrigen(next http.Handler) http.Handler {
	proteccion := http.NewCrossOriginProtection()

	proteccion.SetDenyHandler(
		http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			w.Header().Set("Cache-Control", "no-store")

			http.Error(
				w,
				"Solicitud no autorizada.",
				http.StatusForbidden,
			)
		}),
	)

	return proteccion.Handler(next)
}
