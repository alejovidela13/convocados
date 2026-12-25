package middleware

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type LimitadorSolicitudes struct {
	mu       sync.Mutex
	maximo   int
	ventana  time.Duration
	inicio   time.Time
	cantidad int
}

func NewLimitadorSolicitudes(
	maximo int,
	ventana time.Duration,
) *LimitadorSolicitudes {

	if maximo < 1 || ventana <= 0 {
		panic("configuracion de limite invalida")
	}

	return &LimitadorSolicitudes{
		maximo:  maximo,
		ventana: ventana,
	}
}

func (l *LimitadorSolicitudes) permitir(
	ahora time.Time,
) (bool, time.Duration) {

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.inicio.IsZero() ||
		!ahora.Before(l.inicio.Add(l.ventana)) {

		l.inicio = ahora
		l.cantidad = 0
	}

	if l.cantidad >= l.maximo {
		restante := l.inicio.Add(l.ventana).
			Sub(ahora)

		return false, restante
	}

	l.cantidad++

	return true, 0
}

func (l *LimitadorSolicitudes) Proteger(
	next http.Handler,
) http.Handler {

	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		permitido, espera := l.permitir(time.Now())

		if !permitido {
			segundos := int(
				math.Ceil(espera.Seconds()),
			)

			if segundos < 1 {
				segundos = 1
			}

			w.Header().Set(
				"Retry-After",
				strconv.Itoa(segundos),
			)

			w.Header().Set(
				"Cache-Control", "no-store",
			)

			http.Error(
				w,
				"Demasiadas solicitudes. Intentá nuevamente más tarde.",
				http.StatusTooManyRequests,
			)
			return
		}

		next.ServeHTTP(w, r)
	})
}
