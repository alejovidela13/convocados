package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"

	_ "time/tzdata"
)

// Config contiene la configuración general de Convocados.
type Config struct {
	App AppConfig
	DB  DBConfig
}

// AppConfig contiene la configuración del servidor.
type AppConfig struct {
	Name     string
	Env      string
	Host     string
	Port     string
	BaseURL  string
	Timezone string
	Location *time.Location
}

// DBConfig contiene la configuración de MySQL.
type DBConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
}

// Load carga y valida las variables de entorno.
func Load() (Config, error) {

	// El archivo .env es opcional si las variables
	// ya están configuradas en el sistema operativo.
	if err := godotenv.Load(); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return Config{}, fmt.Errorf(
				"error al cargar el archivo .env: %w", err,
			)
		}
	}

	cfg := Config{
		App: AppConfig{
			Name:     os.Getenv("APP_NAME"),
			Env:      os.Getenv("APP_ENV"),
			Host:     os.Getenv("APP_HOST"),
			Port:     os.Getenv("APP_PORT"),
			BaseURL:  os.Getenv("APP_BASE_URL"),
			Timezone: os.Getenv("APP_TIMEZONE"),
		},
		DB: DBConfig{
			Host:     os.Getenv("DB_HOST"),
			Port:     os.Getenv("DB_PORT"),
			Name:     os.Getenv("DB_NAME"),
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
		},
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	location, err := time.LoadLocation(cfg.App.Timezone)
	if err != nil {
		return Config{}, fmt.Errorf(
			"zona horaria inválida: %w", err,
		)
	}

	cfg.App.Location = location

	return cfg, nil
}

// Validate verifica que la configuración sea válida.
func (c Config) Validate() error {

	required := []struct {
		name  string
		value string
	}{
		{"APP_NAME", c.App.Name},
		{"APP_ENV", c.App.Env},
		{"APP_HOST", c.App.Host},
		{"APP_PORT", c.App.Port},
		{"APP_BASE_URL", c.App.BaseURL},
		{"APP_TIMEZONE", c.App.Timezone},
		{"DB_HOST", c.DB.Host},
		{"DB_PORT", c.DB.Port},
		{"DB_NAME", c.DB.Name},
		{"DB_USER", c.DB.User},
		{"DB_PASSWORD", c.DB.Password},
	}

	for _, variable := range required {
		if strings.TrimSpace(variable.value) == "" {
			return fmt.Errorf(
				"falta la variable obligatoria %s",
				variable.name,
			)
		}
	}

	switch c.App.Env {
	case "development", "testing", "production":
		// Entornos permitidos.
	default:
		return errors.New("APP_ENV no es válido")
	}

	if !validPort(c.App.Port) {
		return errors.New("APP_PORT no es válido")
	}

	if !validPort(c.DB.Port) {
		return errors.New("DB_PORT no es válido")
	}

	baseURL, err := url.Parse(c.App.BaseURL)

	if err != nil ||
		baseURL.Hostname() == "" ||
		baseURL.User != nil ||
		baseURL.RawQuery != "" ||
		baseURL.Fragment != "" ||
		(baseURL.Scheme != "http" &&
			baseURL.Scheme != "https") {

		return errors.New("APP_BASE_URL no es válida")
	}

	if c.App.Env == "production" &&
		baseURL.Scheme != "https" {

		return errors.New(
			"APP_BASE_URL debe utilizar HTTPS en producción",
		)
	}

	if strings.EqualFold(c.DB.User, "root") {
		return errors.New(
			"la aplicación no debe utilizar el usuario root",
		)
	}

	return nil
}

// validPort comprueba el rango permitido de puertos TCP.
func validPort(value string) bool {
	port, err := strconv.Atoi(value)

	return err == nil && port >= 1 && port <= 65535
}

// Address devuelve la dirección del servidor HTTP.
func (c AppConfig) Address() string {
	return net.JoinHostPort(c.Host, c.Port)
}

// Address devuelve la dirección del servidor MySQL.
func (c DBConfig) Address() string {
	return net.JoinHostPort(c.Host, c.Port)
}
