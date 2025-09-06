package pool_test

import (
	"context"
	"log/slog"
	"os"
	"queue-api/pkg/pool"
	"testing"
	"time"
)

func TestWorkerPool_SuccessTask(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cfg := &pool.PoolConfig{
		QueueSize:  10,
		WorkersNum: 1,
		BaseDelay:  10 * time.Millisecond,
		MaxDelay:   50 * time.Millisecond,
	}
	wp, _ := pool.NewWorkerPool(logger, cfg)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		_ = wp.Start(ctx)
	}()

	task := pool.Task{ID: "t1", MaxRetries: 3, ProbabiltySuccess: 0.8, MinTime: 100, MaxTime: 500}

	if err := wp.Submit(task); err != nil {
		t.Fatalf("Submit failed: %v", err)
	}

	time.Sleep(1000 * time.Millisecond)

	status, ok := wp.GetStatus("t1")
	if !ok || status != pool.StatusDone {
		t.Fatalf("expected StatusDone, got %v, ok=%v", status, ok)
	}

	if wp.GetCount() != 1 {
		t.Fatalf("expected count=1, got %d", wp.GetCount())
	}
}

func TestWorkerPool_FailedTask(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cfg := &pool.PoolConfig{
		QueueSize:  10,
		WorkersNum: 1,
		BaseDelay:  1 * time.Millisecond,
		MaxDelay:   5 * time.Millisecond,
	}

	wp, _ :=pool.NewWorkerPool(logger, cfg)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		_ = wp.Start(ctx)
	}()

	task := pool.Task{ID: "t2", MaxRetries: 2, ProbabiltySuccess: 0, MinTime: 100, MaxTime: 500}
	if err := wp.Submit(task); err != nil {
		t.Fatalf("Submit failed: %v", err)
	}

	time.Sleep(1000 * time.Millisecond)

	status, ok := wp.GetStatus("t2")
	if !ok || status != pool.StatusFailed {
		t.Fatalf("expected StatusFailed, got %v, ok=%v", status, ok)
	}
}


func TestWorkerPool_RunningTask(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cfg := &pool.PoolConfig{
		QueueSize:  10,
		WorkersNum: 1,
		BaseDelay:  1 * time.Millisecond,
		MaxDelay:   5 * time.Millisecond,
	}

	wp, _ := pool.NewWorkerPool(logger, cfg)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		_ = wp.Start(ctx)
	}()

	task := pool.Task{ID: "t2", MaxRetries: 2, ProbabiltySuccess: 0.1, MinTime: 100, MaxTime: 500}
	if err := wp.Submit(task); err != nil {
		t.Fatalf("Submit failed: %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	status, ok := wp.GetStatus("t2")
	if !ok || status != pool.StatusRunning {
		t.Fatalf("expected StatusRunning, got %v, ok=%v", status, ok)
	}
}