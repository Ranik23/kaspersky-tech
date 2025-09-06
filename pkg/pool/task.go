package pool

import (
	"errors"
	"math/rand"
	"time"
)

type TaskStatus string

const (
	StatusDone    TaskStatus = "done"
	StatusFailed  TaskStatus = "failed"
	StatusQueued  TaskStatus = "queued"
	StatusRunning TaskStatus = "running"
)

type Task struct {
	ID				  string
	MinTime           int
	MaxTime           int
	ProbabiltySuccess float64
	MaxRetries		  int
}

func (t *Task) Execute() error {
	work_time_ms := time.Duration((rand.Intn(t.MaxTime - t.MinTime + 1) + t.MinTime)) * time.Millisecond

	time.Sleep(work_time_ms)

	if rand.Float64() <= t.ProbabiltySuccess {
		return nil
	}
	return errors.New("fail")
}
