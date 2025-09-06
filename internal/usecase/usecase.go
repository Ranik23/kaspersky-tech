package usecase

import (
	"context"
	"errors"
	"queue-api/internal/domain"
	"queue-api/internal/mapper"
	"queue-api/pkg/pool"
)

type UseCase interface {
	SubmitTask(ctx context.Context, task domain.Task) error
	GetHealthCheck(ctx context.Context, taskID string) (string, error)
}

type usecaseImpl struct {
	workerpool *pool.WorkerPool
}

func NewUseCaseImpl(workerpool *pool.WorkerPool) UseCase {
	return &usecaseImpl{
		workerpool: workerpool,
	}
}

func (u *usecaseImpl) GetHealthCheck(ctx context.Context, taskID string) (string, error){
	status, ok := u.workerpool.GetStatus(taskID)
	if !ok {
		return "", errors.New("failed to get status of the task")
	}
	return string(mapper.FromPoolTaskStatus(status)), nil
}

func (u *usecaseImpl) SubmitTask(ctx context.Context, task domain.Task) error {
	poolTask := mapper.FromDomainToPoolTask(task)
	if err := u.workerpool.Submit(poolTask); err != nil {
		return err
	}
	return nil
}


