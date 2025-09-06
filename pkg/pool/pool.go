package pool

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"math/rand"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type WorkerPool struct {
	tasks         chan Task
	wg            sync.WaitGroup
	numWorkers    int
	success_count int32
	baseDelay     time.Duration
	maxDelay      time.Duration
	doneCh        chan struct{}
	logger        *slog.Logger
	hmap          sync.Map
}

func NewWorkerPool(logger *slog.Logger, cfg *PoolConfig) (*WorkerPool, error) {
	return &WorkerPool{
		tasks:      make(chan Task, cfg.QueueSize),
		numWorkers: cfg.WorkersNum,
		baseDelay:  cfg.BaseDelay,
		maxDelay:   cfg.MaxDelay,
		logger:     logger,
		doneCh:     make(chan struct{}),
		hmap:       sync.Map{},
	}, nil
}

func (wp *WorkerPool) Start(ctx context.Context) error {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	wp.logger.Info("Starting worker pool", slog.Int("workers", wp.numWorkers))

	for i := 0; i < wp.numWorkers; i++ {
		wp.wg.Add(1)
		go func(id int) {
			wp.logger.Info("Worker started", slog.Int("id", id))
			wp.worker(id)
			wp.logger.Info("Worker exited", slog.Int("id", id))
		}(i)
	}

	select {
	case sig := <-sigCh:
		wp.logger.Info("Pool received signal", slog.Any("signal", sig))
	case <-ctx.Done():
		wp.logger.Info("Context cancelled", slog.String("reason", ctx.Err().Error()))
	}
	close(wp.doneCh)
	close(wp.tasks)
	wp.wg.Wait()

	wp.logger.Info("Worker pool stopped",
		slog.Int("success_count", int(wp.success_count)))

	return nil
}

func (wp *WorkerPool) GetStatus(taskID string) (TaskStatus, bool) {
	val, ok := wp.hmap.Load(taskID)
	if !ok {
		wp.logger.Warn("Task not found", slog.String("task_id", taskID))
		return "", false
	}
	status, ok := val.(TaskStatus)
	if !ok {
		wp.logger.Error("Invalid type in Map", slog.String("task_id", taskID))
		return "", false
	}
	wp.logger.Info("Task found", slog.String("task_id", taskID), slog.String("status", string(status)))
	return status, true
}

func (wp *WorkerPool) Submit(task Task) error {
	select {
	case <-wp.doneCh:
		wp.logger.Error("Submit failed: pool is stopped", slog.String("task_id", task.ID))
		return errors.New("worker pool is stopped")
	case wp.tasks <- task:
		wp.hmap.Store(task.ID, StatusQueued)
		wp.logger.Info("Task submitted", slog.String("task_id", task.ID), slog.Int("max_retries", task.MaxRetries))
		return nil
	}
}

func (wp *WorkerPool) GetCount() int {
	count := int(wp.success_count)
	wp.logger.Debug("GetCount", slog.Int("count", count))
	return count
}

func (wp *WorkerPool) worker(id int) {
	defer wp.wg.Done()

	for task := range wp.tasks {
		wp.logger.Info("Worker picked task", slog.Int("worker_id", id), 
						slog.String("task_id", task.ID),
						slog.Int("max_retries", task.MaxRetries))

		wp.hmap.Store(task.ID, StatusRunning)

		var err error
		for attempt := 0; attempt < task.MaxRetries; attempt++ {
			wp.logger.Info("Executing task",
				slog.String("task_id", task.ID),
				slog.Int("attempt", attempt+1))

			if err = task.Execute(); err == nil {
				wp.logger.Info("Task succeeded",
					slog.String("task_id", task.ID),
					slog.Int("worker_id", id),
					slog.Int("attempts", attempt+1))
				break
			}

			wp.logger.Error("Task failed, retrying",
				slog.String("task_id", task.ID),
				slog.Int("worker_id", id),
				slog.Int("attempt", attempt+1),
				slog.String("error", err.Error()))

			if attempt < task.MaxRetries - 1 {
				delay := wp.backoffDuration(attempt)
				wp.logger.Debug("Backoff before retry",
					slog.String("task_id", task.ID),
					slog.Duration("delay", delay))
				time.Sleep(delay)
			}
		}

		if err == nil {
			wp.logger.Info("Task Done",
				slog.String("task_id", task.ID),
				slog.Int("worker_id", id))	
			wp.hmap.Store(task.ID, StatusDone)
			atomic.AddInt32(&wp.success_count, 1)
		} else {
			wp.hmap.Store(task.ID, StatusFailed)
			wp.logger.Error("Task permanently failed",
				slog.String("task_id", task.ID),
				slog.Int("worker_id", id),
				slog.String("error", err.Error()))
		}
	}
}

func (wp *WorkerPool) backoffDuration(attempt int) time.Duration {
	delay := wp.baseDelay * time.Duration(math.Pow(2, float64(attempt)))
	if delay > wp.maxDelay {
		delay = wp.maxDelay
	}
	jitter := time.Duration(rand.Int63n(int64(delay)))
	return jitter
}
