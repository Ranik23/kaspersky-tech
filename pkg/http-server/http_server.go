package httpserver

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
)

type Server struct {
	logger *slog.Logger
	server *http.Server
	config *Config
}

type Config struct {
	Host			  string
	Port              int
	StartMsg          string
}

func New(logger *slog.Logger, config *Config, handler http.Handler) *Server {
	server := &http.Server{
		Handler: handler,
		Addr:    fmt.Sprintf("%s:%d", config.Host, config.Port),
	}

	s := Server{
		logger: logger,
		server: server,
		config: config,
	}

	return &s
}

func (a *Server) Start(ctx context.Context) error {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	errorCh := make(chan error, 1)

	go func() {
		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errorCh <- err
		}
	}()

	select{
	case err := <-errorCh:
		a.logger.Error("HTTP Server failed to start", slog.String("error", err.Error()))
		return err
	case <- ctx.Done():
		a.logger.Info("Context Cancelled")
	case <- sigCh:
		a.logger.Info("Server Received Signal")
	}


	ctx, cancel := context.WithTimeout(context.Background(), 10 * time.Second)
	defer cancel()

	err := a.server.Shutdown(ctx)
	if err != nil {
		return err
	}
	
	return nil
}