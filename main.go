package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shrinit12-projects/rider-backend/cmd"
	logger "github.com/shrinit12-projects/rider-backend/internal/config"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	settings, err := logger.LoadSettings()
	if err != nil {
		return fmt.Errorf("load settings: %w", err)
	}

	app, err := cmd.NewServer(ctx, settings.PostgresDSN, settings.AccessTokenSecret, settings.RedisAddr)
	if err != nil {
		return fmt.Errorf("initialize server: %w", err)
	}
	defer app.Close()

	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", settings.ServerPort),
		Handler:           app.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErr := make(chan error, 1)

	go func() {
		serverErr <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shut down HTTP server: %w", err)
		}
	}

	return nil

}
