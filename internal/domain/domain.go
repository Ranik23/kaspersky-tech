package domain

type Task struct {
	ID         string
	Payload    string
	MaxRetries int
}

type TaskStatus string

const (
	StatusDone    TaskStatus = "done"
	StatusFailed  TaskStatus = "failed"
	StatusQueued  TaskStatus = "queued"
	StatusRunning TaskStatus = "running"
)