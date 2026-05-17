package tasks

import "context"

type Store interface {
	CreateTask(ctx context.Context, task Task) (Task, error)
	GetTask(ctx context.Context, taskID string) (Task, error)
	UpdateTask(ctx context.Context, task Task) (Task, error)
	ListTasks(ctx context.Context, limit int) ([]Task, error)
}

var ErrNotFound = errString("task not found")

type errString string

func (e errString) Error() string {
	return string(e)
}
