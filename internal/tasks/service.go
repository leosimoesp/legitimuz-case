package tasks

import (
	"context"
	"log"
	"time"
)

type TaskService interface {
	CreateTask(ctx context.Context, task Task) (TaskResponse, error)
	GetTasks(ctx context.Context, params FilterParams) ([]TaskResponse, error)
}

type taskServiceImpl struct {
	repo TaskRepository
}

func NewTaskService(taskRepo TaskRepository) TaskService {
	return &taskServiceImpl{repo: taskRepo}
}
func (s *taskServiceImpl) CreateTask(ctx context.Context, task Task) (TaskResponse, error) {
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var response TaskResponse
	err := s.repo.Create(ctxWithTimeout, task)
	if err != nil {
		log.Default().Println("error creating task:", err)
		return TaskResponse{}, err
	}
	return response, nil
}

func (s *taskServiceImpl) GetTasks(ctx context.Context, params FilterParams) ([]TaskResponse, error) {
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tasks, err := s.repo.FindByFilters(ctxWithTimeout, params)
	if err != nil {
		log.Default().Println("error getting tasks:", err)
		return nil, err
	}
	return tasks, nil
}
