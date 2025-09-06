package app

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"log"
	"log/slog"
	"queue-api/internal/config"
	"queue-api/internal/controllers"
	"queue-api/internal/usecase"
	"queue-api/pkg/closer"
	httpserver "queue-api/pkg/http-server"
	workerpool "queue-api/pkg/pool"
)


type App struct {
	usecase			usecase.UseCase	   
	logger  		*slog.Logger
	cfg 			*config.Config
	closer 			*closer.Closer
	httpServer		*httpserver.Server
	pool			*workerpool.WorkerPool
}

func NewApp() (*App, error) {

	closer := closer.NewCloser()

	logger := slog.Default()
	
	cfg, err := config.LoadConfig("configs/config.json")
	if err != nil {
		logger.Error("Failed to laod the config", slog.String("error", err.Error()))
		return nil, err
	}
	logger.Info("Configuration loaded")

	cfgWorkerPool := &workerpool.PoolConfig{
		WorkersNum: cfg.WorkerPool.WorkersNum,
		QueueSize: 	cfg.WorkerPool.QueueSize,
		BaseDelay: 	time.Duration(cfg.WorkerPool.BaseDelay) * time.Millisecond,
		MaxDelay: 	time.Duration(cfg.WorkerPool.MaxDelay) * time.Millisecond,
	}

	pool, err := workerpool.NewWorkerPool(logger, cfgWorkerPool)
	if err != nil {
		logger.Error("Failed to create Worker Pool", slog.String("error", err.Error()))
		return nil, err
	}

	usecase := usecase.NewUseCaseImpl(pool)

	cfgHTTPServer := &httpserver.Config{
		Host: cfg.PublicServer.Host,
		Port: cfg.PublicServer.Port,
	}

	router := http.NewServeMux()

	controller := controllers.NewController(usecase, logger)

	router.HandleFunc("/enqueue", controller.PostEnqueue)
	router.HandleFunc("/healthcheck", controller.GetHealthCheck)

	httpServer := httpserver.New(logger, cfgHTTPServer, router)

	return &App{
		usecase:        usecase,	
		logger:     	logger,
		cfg:        	cfg,
		httpServer: 	httpServer,
		closer: 		closer,
		pool:			pool,
	}, nil
}

func (a *App) Start(ctx context.Context) error {
	errCh := make(chan error, 2)

	var wg sync.WaitGroup
	wg.Add(2)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		defer wg.Done()
		if err := a.httpServer.Start(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
			a.logger.Error("Failed to start HTTP Server", slog.String("error", err.Error()))
			errCh <- err
			cancel()
		}
	}()

	go func() {
		defer wg.Done()
		if err := a.pool.Start(ctx); err != nil {
			a.logger.Error("Failed to start Pool", slog.String("error", err.Error()))
			errCh <- err
			cancel()
		}
	}()
	select {
	case <-sigCh:
		a.logger.Info("Signal received")
	case <-ctx.Done():
		a.logger.Info("Context cancelled, stopping components")
	case err := <-errCh:
		a.logger.Error("Component failed", slog.String("error", err.Error()))
	}

	if err := a.closer.Close(context.Background()); err != nil {
		log.Fatal(err)
	}

	wg.Wait()

	a.logger.Info("Server gracefully stopped")
	return nil
}

