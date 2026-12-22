package repositories

import (
	"database/sql"
	"fmt"
)

// scanner define el comportamiento comun de sql.Row
// y sql.Rows para la lectura de registros.
type scanner interface {
	Scan(dest ...any) error
}

// Verificaciones de compatibilidad en compilacion.
var (
	_ scanner = (*sql.Row)(nil)
	_ scanner = (*sql.Rows)(nil)
)

// convertirHash32 convierte un valor binario de MySQL
// en un arreglo de exactamente 32 bytes.
func convertirHash32(valor []byte) ([32]byte, error) {
	var hash [32]byte

	if len(valor) != len(hash) {
		return hash, fmt.Errorf(
			"longitud de hash invalida: esperados %d bytes, recibidos %d",
			len(hash),
			len(valor),
		)
	}

	copy(hash[:], valor)

	return hash, nil
}

// obtenerIDInsertado recupera y valida el identificador
// generado automaticamente por MySQL.
func obtenerIDInsertado(resultado sql.Result) (uint64, error) {
	id, err := resultado.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf(
			"obtener identificador insertado: %w",
			clasificarError(err),
		)
	}

	if id <= 0 {
		return 0, fmt.Errorf(
			"identificador insertado invalido: %d",
			id,
		)
	}

	return uint64(id), nil
}
