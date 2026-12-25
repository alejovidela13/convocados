package auth

import (
	"context"
	"errors"
)

var ErrCapacidadCriptografica = errors.New(
	"capacidad criptografica temporalmente agotada",
)

type LimitadorCriptografico struct {
	cupos chan struct{}
}

func NewLimitadorCriptografico(
	maximo int,
) *LimitadorCriptografico {

	if maximo < 1 {
		panic("el limite debe ser mayor que cero")
	}

	return &LimitadorCriptografico{
		cupos: make(chan struct{}, maximo),
	}
}

// Ejecutar limita la cantidad de operaciones simultaneas.
// Si no hay capacidad, rechaza sin formar una cola.
func (l *LimitadorCriptografico) Ejecutar(
	ctx context.Context,
	operacion func() error,
) error {

	if err := ctx.Err(); err != nil {
		return err
	}

	select {
	case l.cupos <- struct{}{}:
		defer func() {
			<-l.cupos
		}()

		if err := ctx.Err(); err != nil {
			return err
		}

		return operacion()

	default:
		return ErrCapacidadCriptografica
	}
}
