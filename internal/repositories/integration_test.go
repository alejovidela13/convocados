//go:build integration

package repositories

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"path/filepath"
	"testing"
	"time"

	"github.com/joho/godotenv"

	"github.com/alejovidela13/convocados/internal/config"
	"github.com/alejovidela13/convocados/internal/database"
)

// abrirBasePruebas establece una conexion exclusiva
// con la base de datos convocados_test.
func abrirBasePruebas(t *testing.T) *sql.DB {
	t.Helper()

	ruta := filepath.Join("..", "..", ".env.test")

	valores, err := godotenv.Read(ruta)
	if err != nil {
		t.Fatal("no se pudo leer .env.test")
	}

	// Impedir conexiones accidentales a otros entornos.
	if valores["APP_ENV"] != "testing" {
		t.Fatal("APP_ENV debe ser testing")
	}

	if valores["DB_NAME"] != "convocados_test" {
		t.Fatal("base de datos de pruebas incorrecta")
	}

	if valores["DB_USER"] != "convocados_test_app" {
		t.Fatal("usuario de pruebas incorrecto")
	}

	if valores["DB_HOST"] != "127.0.0.1" {
		t.Fatal("las pruebas requieren MySQL local")
	}

	if valores["DB_PORT"] != "3306" {
		t.Fatal("puerto de MySQL inesperado")
	}

	if valores["DB_PASSWORD"] == "" {
		t.Fatal("falta la contrasena de pruebas")
	}

	cfg := config.DBConfig{
		Host:     valores["DB_HOST"],
		Port:     valores["DB_PORT"],
		Name:     valores["DB_NAME"],
		User:     valores["DB_USER"],
		Password: valores["DB_PASSWORD"],
	}

	ctx, cancelar := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancelar()

	db, err := database.Open(ctx, cfg)
	if err != nil {
		t.Fatal("no se pudo conectar a MySQL de pruebas")
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error("no se pudo cerrar la conexion")
		}
	})

	var nombreBase string
	var usuarioActual string

	err = db.QueryRowContext(
		ctx,
		"SELECT DATABASE(), CURRENT_USER()",
	).Scan(&nombreBase, &usuarioActual)

	if err != nil {
		t.Fatal("no se pudo verificar la conexion")
	}

	if nombreBase != "convocados_test" {
		t.Fatal("la conexion utiliza una base incorrecta")
	}

	if usuarioActual != "convocados_test_app@127.0.0.1" {
		t.Fatal("la conexion utiliza un usuario incorrecto")
	}

	return db
}

// iniciarTransaccionPrueba crea una transaccion
// que se revierte al finalizar la prueba.
func iniciarTransaccionPrueba(
	t *testing.T,
) (context.Context, *Repositories) {

	t.Helper()

	db := abrirBasePruebas(t)

	ctx, cancelar := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)

	t.Cleanup(cancelar)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("iniciar transaccion: %v", err)
	}

	t.Cleanup(func() {
		err := tx.Rollback()

		if err != nil && err != sql.ErrTxDone {
			t.Errorf("revertir transaccion: %v", err)
		}
	})

	return ctx, New(tx)
}

// emailPrueba genera un correo ficticio y unico.
func emailPrueba(t *testing.T) string {
	t.Helper()

	var datos [12]byte

	if _, err := rand.Read(datos[:]); err != nil {
		t.Fatal("no se pudo generar el email de prueba")
	}

	return "prueba-" +
		hex.EncodeToString(datos[:]) +
		"@example.invalid"
}

// telefonoPrueba genera un identificador telefonico
// ficticio para pruebas de persistencia.
func telefonoPrueba(t *testing.T) string {
	t.Helper()

	var datos [12]byte

	if _, err := rand.Read(datos[:]); err != nil {
		t.Fatal("no se pudo generar el telefono de prueba")
	}

	telefono := "+999"

	for _, dato := range datos {
		telefono += string('0' + rune(dato%10))
	}

	return telefono
}

// ahoraPrueba utiliza la precision temporal
// admitida por DATETIME(6) de MySQL.
func ahoraPrueba() time.Time {
	return time.Now().UTC().Truncate(time.Microsecond)
}

func TestIntegracionConexionMySQL(t *testing.T) {
	db := abrirBasePruebas(t)

	ctx, cancelar := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancelar()

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("comprobar conexion: %v", err)
	}
}
