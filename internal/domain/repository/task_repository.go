package repository

import (
	"context"
	"task-tracker/internal/domain/types"
)

type TaskRepository interface {
	Ping(ctx context.Context) error

	Create(ctx context.Context, task *types.Task) error

	List(ctx context.Context, done *bool, limit, offset int) ([]types.Task, error)

	GetByID(ctx context.Context, id uint) (*types.Task, error)

	Update(ctx context.Context, id uint, title *string, done *bool) (*types.Task, error)

	Delete(ctx context.Context, id uint) error
}
