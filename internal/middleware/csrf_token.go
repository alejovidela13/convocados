package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/alejovidela13/convocados/internal/auth"
)

type CSRF struct {
	secure bool
}

func NewCSRF(secure bool) *CSRF {
	return &CSRF{secure: secure}
}

func (c *CSRF) nombreCookie() string {
	if c.secure {
		return "__Host-convocados_csrf"
	}

	return "convocados_csrf_dev"
}

// Emitir reutiliza un token valido o genera uno nuevo.
func (c *CSRF) Emitir(
	w http.ResponseWriter,
	r *http.Request,
) (string, error) {

	w.Header().Set("Cache-Control", "no-store")

	cookie, err := r.Cookie(c.nombreCookie())

	if err == nil {
		if _, err := auth.HashToken(cookie.Value); err == nil {
			return cookie.Value, nil
		}
	}

	token, _, err := auth.GenerarToken()
	if err != nil {
		return "", err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     c.nombreCookie(),
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   c.secure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   7200,
	})

	return token, nil
}

// ProtegerFormulario comprueba el token enviado
// antes de ejecutar el controlador.
func (c *CSRF) ProtegerFormulario(
	next http.Handler,
) http.Handler {

	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.Header().Set("Cache-Control", "no-store")

		r.Body = http.MaxBytesReader(
			w, r.Body, 32*1024,
		)

		if err := r.ParseForm(); err != nil {
			http.Error(
				w,
				"Formulario inválido.",
				http.StatusBadRequest,
			)
			return
		}

		cookie, err := r.Cookie(c.nombreCookie())

		if err != nil {
			rechazarCSRF(w)
			return
		}

		valores := r.PostForm["csrf_token"]

		if len(valores) != 1 {
			rechazarCSRF(w)
			return
		}

		token := valores[0]

		if _, err := auth.HashToken(token); err != nil {
			rechazarCSRF(w)
			return
		}

		if _, err := auth.HashToken(cookie.Value); err != nil {
			rechazarCSRF(w)
			return
		}

		if subtle.ConstantTimeCompare(
			[]byte(cookie.Value),
			[]byte(token),
		) != 1 {
			rechazarCSRF(w)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func rechazarCSRF(w http.ResponseWriter) {
	http.Error(
		w,
		"Solicitud no autorizada. Volvé a cargar el formulario.",
		http.StatusForbidden,
	)
}
