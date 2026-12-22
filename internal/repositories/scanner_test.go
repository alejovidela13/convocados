package repositories

import (
	"bytes"
	"database/sql"
	"errors"
	"testing"
)

func TestConvertirHash32Valido(t *testing.T) {
	entrada := bytes.Repeat([]byte{0xAB}, 32)

	hash, err := convertirHash32(entrada)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	if !bytes.Equal(hash[:], entrada) {
		t.Fatal("el hash obtenido no coincide")
	}

	// Verificar que el resultado sea una copia independiente.
	entrada[0] = 0x00

	if hash[0] != 0xAB {
		t.Fatal("el hash fue modificado indirectamente")
	}
}

func TestConvertirHash32LongitudInvalida(t *testing.T) {
	longitudes := []int{0, 16, 31, 33, 64}

	for _, longitud := range longitudes {
		entrada := make([]byte, longitud)

		_, err := convertirHash32(entrada)

		if err == nil {
			t.Errorf(
				"se esperaba un error para longitud %d",
				longitud,
			)
		}
	}
}

func TestObtenerIDInsertadoValido(t *testing.T) {
	resultado := resultadoSQLPrueba{id: 125}

	id, err := obtenerIDInsertado(resultado)

	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	if id != 125 {
		t.Fatalf("ID esperado 125, obtenido %d", id)
	}
}

func TestObtenerIDInsertadoInvalido(t *testing.T) {
	ids := []int64{0, -1, -100}

	for _, id := range ids {
		resultado := resultadoSQLPrueba{id: id}

		_, err := obtenerIDInsertado(resultado)

		if err == nil {
			t.Errorf(
				"se esperaba un error para ID %d",
				id,
			)
		}
	}
}

func TestObtenerIDInsertadoErrorSQL(t *testing.T) {
	original := errors.New("error de insercion")

	resultado := resultadoSQLPrueba{
		err: original,
	}

	_, err := obtenerIDInsertado(resultado)

	if !errors.Is(err, original) {
		t.Fatal("no se conservo el error original")
	}
}

// resultadoSQLPrueba simula el resultado de una
// operacion SQL sin utilizar una base de datos.
type resultadoSQLPrueba struct {
	id  int64
	err error
}

func (r resultadoSQLPrueba) LastInsertId() (int64, error) {
	return r.id, r.err
}

func (r resultadoSQLPrueba) RowsAffected() (int64, error) {
	return 1, r.err
}

var _ sql.Result = resultadoSQLPrueba{}
