package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alejovidela13/convocados/internal/config"
	"github.com/alejovidela13/convocados/internal/database"
	"github.com/alejovidela13/convocados/internal/middleware"
	"github.com/alejovidela13/convocados/internal/render"
	"github.com/alejovidela13/convocados/internal/routes"
)

func main() {

	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, nil),
	)

	if err := run(logger); err != nil {
		logger.Error(
			"Error en la aplicación",
			"error", err,
		)

		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {

	// 1. Cargar la configuración.
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("configuración inválida: %w", err)
	}

	logger.Info(
		"Configuración cargada",
		"aplicacion", cfg.App.Name,
		"entorno", cfg.App.Env,
		"zona_horaria", cfg.App.Timezone,
	)

	// 2. Preparar el contexto de la aplicación.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// 3. Establecer la conexión con MySQL.
	db, err := database.Open(ctx, cfg.DB)
	if err != nil {
		return err
	}
	defer db.Close()

	logger.Info(
		"Conexión con MySQL establecida",
		"base_de_datos", cfg.DB.Name,
	)

	renderer, err := render.New("web/templates")
	if err != nil {
		return fmt.Errorf("inicializar plantillas HTML: %w", err)
	}

	logger.Info("Plantillas HTML cargadas correctamente")

	handler := routes.New(db, logger, renderer, cfg.App.Name)

	// Aplicar los middlewares.
	handler = middleware.SecurityHeaders(handler)
	handler = middleware.Recovery(logger)(handler)
	handler = middleware.Logger(logger)(handler)
	handler = middleware.RequestID(handler)

	// 5. Configurar el servidor HTTP.
	server := &http.Server{
		Addr:              cfg.App.Address(),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	serverErrors := make(chan error, 1)

	// 6. Iniciar el servidor.
	go func() {
		logger.Info(
			"Iniciando servidor HTTP",
			"direccion", server.Addr,
			"url", cfg.App.BaseURL,
		)

		serverErrors <- server.ListenAndServe()
	}()

	// 7. Esperar una señal de cierre o un error.
	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("error del servidor HTTP: %w", err)
		}

	case <-ctx.Done():
		logger.Info("Deteniendo servidor HTTP")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("error al cerrar el servidor: %w", err)
		}
	}

	logger.Info("Servidor detenido correctamente")

	return nil
}
