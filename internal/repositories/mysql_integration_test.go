//go:build integration

package repositories

import (
	"errors"

	"github.com/go-sql-driver/mysql"
)

// esErrorBloqueoNowait identifica el error generado
// cuando MySQL no puede adquirir un bloqueo inmediato.
func esErrorBloqueoNowait(err error) bool {
	var mysqlErr *mysql.MySQLError

	if !errors.As(err, &mysqlErr) {
		return false
	}

	return mysqlErr.Number == 3572
}
