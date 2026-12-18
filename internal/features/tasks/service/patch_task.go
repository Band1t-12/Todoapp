package tasks_service

import (
	"context"
	"fmt"

	"github.com/Band1t-12/Todoapp/internal/core/domain"
)

func (s *TasksService) PatchTask(ctx context.Context, taskID int, taskPatch domain.TaskPatch) (domain.Task, error) {
	task, err := s.taskRepository.GetTask(ctx, taskID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("Get task: %w", err)
	}

	if err := task.ApplyPatch(taskPatch); err != nil {
		return domain.Task{}, fmt.Errorf("Apply patch task: %w", err)
	}

	patchedTask, err := s.taskRepository.PatchTask(ctx, taskID, task)
	if err != nil {
		return domain.Task{}, fmt.Errorf("Patch task: %w", err)
	}

	return patchedTask, nil
}
