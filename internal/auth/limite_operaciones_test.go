package auth

import (
	"context"
	"errors"
	"testing"
)

func TestLimitadorCriptograficoCapacidad(t *testing.T) {
	limitador := NewLimitadorCriptografico(1)
	ctx := context.Background()

	err := limitador.Ejecutar(ctx, func() error {
		err := limitador.Ejecutar(
			ctx,
			func() error {
				t.Error("no deberia ejecutarse")
				return nil
			},
		)

		if !errors.Is(
			err,
			ErrCapacidadCriptografica,
		) {
			t.Errorf("error inesperado: %v", err)
		}

		return nil
	})

	if err != nil {
		t.Fatal(err)
	}

	err = limitador.Ejecutar(ctx, func() error {
		return nil
	})

	if err != nil {
		t.Fatal("el cupo debio liberarse")
	}
}

func TestLimitadorCriptograficoError(t *testing.T) {
	limitador := NewLimitadorCriptografico(1)
	ctx := context.Background()

	errEsperado := errors.New("error de prueba")

	err := limitador.Ejecutar(ctx, func() error {
		return errEsperado
	})

	if !errors.Is(err, errEsperado) {
		t.Fatal("debe conservarse el error original")
	}

	err = limitador.Ejecutar(ctx, func() error {
		return nil
	})

	if err != nil {
		t.Fatal("el cupo debe liberarse ante errores")
	}
}

func TestLimitadorCriptograficoContextoCancelado(
	t *testing.T,
) {
	limitador := NewLimitadorCriptografico(1)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	cancel()

	err := limitador.Ejecutar(ctx, func() error {
		t.Error("no debe ejecutarse")
		return nil
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatal("se esperaba contexto cancelado")
	}
}
