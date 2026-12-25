package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProteccionOrigen(t *testing.T) {
	handler := ProteccionOrigen(
		http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			w.WriteHeader(http.StatusOK)
		}),
	)

	casos := []struct {
		nombre   string
		metodo   string
		origen   string
		fetch    string
		esperado int
	}{
		{
			"GET externo",
			http.MethodGet,
			"https://externo.example",
			"cross-site",
			http.StatusOK,
		},
		{
			"POST mismo origen",
			http.MethodPost,
			"https://convocados.example",
			"same-origin",
			http.StatusOK,
		},
		{
			"POST externo",
			http.MethodPost,
			"https://externo.example",
			"cross-site",
			http.StatusForbidden,
		},
		{
			"POST origen externo sin fetch",
			http.MethodPost,
			"https://externo.example",
			"",
			http.StatusForbidden,
		},
		{
			"DELETE externo",
			http.MethodDelete,
			"https://externo.example",
			"cross-site",
			http.StatusForbidden,
		},
		{
			"POST mismo origen sin fetch",
			http.MethodPost,
			"https://convocados.example",
			"",
			http.StatusOK,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			req := httptest.NewRequest(
				caso.metodo,
				"https://convocados.example/registro",
				nil,
			)

			if caso.origen != "" {
				req.Header.Set("Origin", caso.origen)
			}

			if caso.fetch != "" {
				req.Header.Set(
					"Sec-Fetch-Site",
					caso.fetch,
				)
			}

			res := httptest.NewRecorder()

			handler.ServeHTTP(res, req)

			if res.Code != caso.esperado {
				t.Fatalf(
					"estado obtenido: %d; esperado: %d",
					res.Code,
					caso.esperado,
				)
			}
		})
	}
}
