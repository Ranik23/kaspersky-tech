package mapper

import (
	"queue-api/internal/controllers/dto"
	"queue-api/internal/domain"
	"queue-api/pkg/pool"
)

func FromDomainToPoolTask(task domain.Task) pool.Task {
	return pool.Task{
		ID:                task.ID,
		MaxRetries:        task.MaxRetries,
		MinTime:           100,
		MaxTime:           500,
		ProbabiltySuccess: 0.8,
	}
}

func FromPoolTaskStatus(status pool.TaskStatus) domain.TaskStatus {
	switch status {
	case pool.StatusDone:
		return domain.StatusDone
	case pool.StatusFailed:
		return domain.StatusFailed
	case pool.StatusQueued:
		return domain.StatusQueued
	case pool.StatusRunning:
		return domain.StatusRunning
	default:
		return ""
	}
}

func FromRequestToDomainTask(req dto.PostEnqueueRequest) domain.Task {
	return domain.Task{
		ID: 		req.ID,
		Payload: 	req.Payload,
		MaxRetries: req.MaxRetries,
	}
}