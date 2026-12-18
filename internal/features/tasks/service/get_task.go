package tasks_service

import (
	"context"
	"fmt"

	"github.com/Band1t-12/Todoapp/internal/core/domain"
)

func (s *TasksService) GetTask(ctx context.Context, taskID int) (domain.Task, error) {
	task, err := s.taskRepository.GetTask(ctx, taskID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("Get task: %w", err)
	}

	return task, nil
}
