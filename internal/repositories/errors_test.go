package repositories

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/go-sql-driver/mysql"
)

func TestClasificarError(t *testing.T) {
	casos := []struct {
		nombre   string
		entrada  error
		esperado error
	}{
		{
			"registro no encontrado",
			sql.ErrNoRows,
			ErrNoEncontrado,
		},
		{
			"registro duplicado",
			&mysql.MySQLError{Number: 1062},
			ErrDuplicado,
		},
		{
			"registro referenciado",
			&mysql.MySQLError{Number: 1451},
			ErrIntegridadReferencial,
		},
		{
			"referencia inexistente",
			&mysql.MySQLError{Number: 1452},
			ErrIntegridadReferencial,
		},
		{
			"valor nulo no permitido",
			&mysql.MySQLError{Number: 1048},
			ErrRestriccion,
		},
		{
			"restriccion CHECK",
			&mysql.MySQLError{Number: 3819},
			ErrRestriccion,
		},
		{
			"tiempo de espera de bloqueo",
			&mysql.MySQLError{Number: 1205},
			ErrConflictoConcurrente,
		},
		{
			"interbloqueo",
			&mysql.MySQLError{Number: 1213},
			ErrConflictoConcurrente,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			resultado := clasificarError(caso.entrada)

			if !errors.Is(resultado, caso.esperado) {
				t.Fatalf(
					"esperado %v, obtenido %v",
					caso.esperado,
					resultado,
				)
			}

			if !errors.Is(resultado, caso.entrada) {
				t.Fatal("no se conservo el error original")
			}
		})
	}
}

func TestClasificarErrorNil(t *testing.T) {
	if clasificarError(nil) != nil {
		t.Fatal("se esperaba un error nil")
	}
}

func TestClasificarErrorDesconocido(t *testing.T) {
	original := errors.New("error desconocido")

	resultado := clasificarError(original)

	if !errors.Is(resultado, original) {
		t.Fatal("no se conservo el error desconocido")
	}
}

func TestClasificarErrorIntegridadReferencialAdicional(t *testing.T) {
	for _, codigo := range []uint16{1216, 1217} {

		original := &mysql.MySQLError{
			Number:  codigo,
			Message: "foreign key constraint fails",
		}

		resultado := clasificarError(original)

		if !errors.Is(resultado, ErrIntegridadReferencial) {
			t.Errorf(
				"codigo %d: se esperaba ErrIntegridadReferencial",
				codigo,
			)
		}

		if !errors.Is(resultado, original) {
			t.Errorf(
				"codigo %d: no se conservo el error original",
				codigo,
			)
		}
	}
}
