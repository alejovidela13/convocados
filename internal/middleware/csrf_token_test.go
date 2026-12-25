package middleware

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestCSRFEmitirCookie(t *testing.T) {
	csrf := NewCSRF(true)

	req := httptest.NewRequest(
		http.MethodGet,
		"https://convocados.example/registro",
		nil,
	)

	res := httptest.NewRecorder()

	token, err := csrf.Emitir(res, req)
	if err != nil {
		t.Fatal(err)
	}

	cookies := res.Result().Cookies()

	if len(cookies) != 1 {
		t.Fatal("se esperaba una cookie")
	}

	cookie := cookies[0]

	if cookie.Name != "__Host-convocados_csrf" ||
		cookie.Value != token ||
		!cookie.HttpOnly ||
		!cookie.Secure ||
		cookie.Path != "/" ||
		cookie.Domain != "" ||
		cookie.SameSite != http.SameSiteStrictMode {

		t.Fatal("configuracion incorrecta de cookie")
	}
}

func TestCSRFReutilizarToken(t *testing.T) {
	csrf := NewCSRF(false)

	req := httptest.NewRequest(
		http.MethodGet, "/registro", nil,
	)

	res := httptest.NewRecorder()

	token, err := csrf.Emitir(res, req)
	if err != nil {
		t.Fatal(err)
	}

	req.AddCookie(res.Result().Cookies()[0])

	otroToken, err := csrf.Emitir(
		httptest.NewRecorder(), req,
	)

	if err != nil || token != otroToken {
		t.Fatal("debe reutilizarse el token valido")
	}
}

func TestCSRFProtegerFormulario(t *testing.T) {
	csrf := NewCSRF(false)

	req := httptest.NewRequest(
		http.MethodGet, "/registro", nil,
	)

	res := httptest.NewRecorder()

	token, err := csrf.Emitir(res, req)
	if err != nil {
		t.Fatal(err)
	}

	cookie := res.Result().Cookies()[0]

	handler := csrf.ProtegerFormulario(
		http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			w.WriteHeader(http.StatusOK)
		}),
	)

	casos := []struct {
		nombre string
		token  string
		cookie bool
		estado int
	}{
		{"valido", token, true, http.StatusOK},
		{"sin cookie", token, false, http.StatusForbidden},
		{"sin token", "", true, http.StatusForbidden},
		{"token incorrecto", "invalido", true, http.StatusForbidden},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			form := url.Values{}

			form.Set("csrf_token", caso.token)

			req := httptest.NewRequest(
				http.MethodPost,
				"/registro",
				strings.NewReader(form.Encode()),
			)

			req.Header.Set(
				"Content-Type",
				"application/x-www-form-urlencoded",
			)

			if caso.cookie {
				req.AddCookie(cookie)
			}

			res := httptest.NewRecorder()

			handler.ServeHTTP(res, req)

			if res.Code != caso.estado {
				t.Fatalf(
					"estado obtenido: %d; esperado: %d",
					res.Code, caso.estado,
				)
			}
		})
	}
}
