package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/alejovidela13/convocados/internal/config"
)

// Open establece y verifica la conexión con MySQL.
func Open(ctx context.Context, cfg config.DBConfig) (*sql.DB, error) {

	mysqlConfig := mysql.NewConfig()

	mysqlConfig.User = cfg.User
	mysqlConfig.Passwd = cfg.Password
	mysqlConfig.Net = "tcp"
	mysqlConfig.Addr = cfg.Address()
	mysqlConfig.DBName = cfg.Name

	// Interpretación de fechas y horarios.
	mysqlConfig.ParseTime = true
	mysqlConfig.Loc = time.UTC

	// Configuración de caracteres.
	mysqlConfig.Collation = "utf8mb4_0900_ai_ci"

	// Configuración de la sesión MySQL.
	mysqlConfig.Params = map[string]string{
		"time_zone": "'+00:00'",
	}

	// Tiempos máximos de espera.
	mysqlConfig.Timeout = 5 * time.Second
	mysqlConfig.ReadTimeout = 10 * time.Second
	mysqlConfig.WriteTimeout = 10 * time.Second

	// Crear el conector sin exponer las credenciales.
	connector, err := mysql.NewConnector(mysqlConfig)
	if err != nil {
		return nil, fmt.Errorf(
			"error al configurar el conector MySQL: %w",
			err,
		)
	}

	db := sql.OpenDB(connector)

	// Configuración del pool de conexiones.
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	// Verificar que la base de datos esté disponible.
	pingCtx, cancel := context.WithTimeout(
		ctx,
		5*time.Second,
	)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()

		return nil, fmt.Errorf(
			"no se pudo establecer conexión con MySQL: %w",
			err,
		)
	}

	return db, nil
}
