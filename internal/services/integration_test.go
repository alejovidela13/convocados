//go:build integration

package services

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/joho/godotenv"

	"github.com/alejovidela13/convocados/internal/config"
	"github.com/alejovidela13/convocados/internal/database"
)

func abrirBasePruebas(t *testing.T) *sql.DB {
	t.Helper()

	env, err := godotenv.Read("../../.env.test")
	if err != nil {
		t.Fatal(err)
	}

	if env["APP_ENV"] != "testing" ||
		env["DB_NAME"] != "convocados_test" ||
		env["DB_USER"] != "convocados_test_app" ||
		env["DB_HOST"] != "127.0.0.1" ||
		env["DB_PORT"] != "3306" {

		t.Fatal("configuracion de pruebas insegura")
	}

	cfg := config.DBConfig{
		Host:     env["DB_HOST"],
		Port:     env["DB_PORT"],
		Name:     env["DB_NAME"],
		User:     env["DB_USER"],
		Password: env["DB_PASSWORD"],
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 10*time.Second,
	)
	defer cancel()

	db, err := database.Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})

	var nombreBase string
	var usuario string

	err = db.QueryRowContext(
		ctx,
		"SELECT DATABASE(), CURRENT_USER()",
	).Scan(&nombreBase, &usuario)

	if err != nil {
		t.Fatal(err)
	}

	if nombreBase != "convocados_test" ||
		usuario != "convocados_test_app@127.0.0.1" {

		t.Fatal("conexion de pruebas no autorizada")
	}

	return db
}

func contextoIntegracion(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithTimeout(
		context.Background(), 30*time.Second,
	)

	t.Cleanup(cancel)

	return ctx
}
