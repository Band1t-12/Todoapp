package tasks_service

import (
	"context"
	"fmt"

	"github.com/Band1t-12/Todoapp/internal/core/domain"
)

func (s *TasksService) CreateTask(ctx context.Context, task domain.Task) (domain.Task, error) {
	if err := task.Validate(); err != nil {
		return domain.Task{}, fmt.Errorf("Validate task domain: %w", err)
	}

	task, err := s.taskRepository.CreateTask(ctx, task)
	if err != nil {
		return domain.Task{}, fmt.Errorf("Create task: %w", err)
	}

	return task, nil
}
