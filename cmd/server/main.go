package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/rs/zerolog"

	"newapi-image-task-go/internal/app"
	"newapi-image-task-go/internal/config"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger, closeLog, err := newLogger(cfg)
	if err != nil {
		return err
	}
	defer closeLog()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	application, err := app.New(ctx, cfg, logger)
	if err != nil {
		return err
	}
	errCh := startServer(application, logger)
	if err := waitForStop(errCh); err != nil {
		cancel()
		return err
	}
	cancel()
	if err := application.Shutdown(context.Background()); err != nil {
		return err
	}
	return <-errCh
}

func newLogger(cfg config.Config) (zerolog.Logger, func(), error) {
	if err := os.MkdirAll(cfg.LogDir, 0o755); err != nil {
		return zerolog.Logger{}, nil, err
	}
	logFile, err := os.OpenFile(cfg.LogDir+"/app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return zerolog.Logger{}, nil, err
	}
	writer := zerolog.MultiLevelWriter(os.Stdout, logFile)
	logger := zerolog.New(writer).With().Timestamp().Logger()
	return logger, func() { _ = logFile.Close() }, nil
}

func startServer(application *app.App, logger zerolog.Logger) <-chan error {
	errCh := make(chan error, 1)
	go func() {
		logger.Info().Str("addr", application.Server.Addr).Msg("server starting")
		err := application.Server.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			errCh <- nil
			return
		}
		errCh <- err
	}()
	return errCh
}

func waitForStop(errCh <-chan error) error {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-errCh:
		return err
	case <-signals:
		return nil
	}
}
