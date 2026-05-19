package service

import (
	"testing"
	"time"

	"newapi-image-task-go/internal/model"
)

func TestRunningTaskElapsedUsesCurrentTime(t *testing.T) {
	createdAt := time.Date(2026, 5, 19, 12, 0, 0, 0, time.UTC)
	now := createdAt.Add(12 * time.Second)
	task := model.Task{
		Status:    model.TaskProcessing,
		CreatedAt: createdAt,
		UpdatedAt: createdAt,
	}

	if got := responseElapsedMS(task, now); got != 12000 {
		t.Fatalf("elapsed = %d, want 12000", got)
	}
}

func TestFinishedTaskElapsedUsesUpdatedTime(t *testing.T) {
	createdAt := time.Date(2026, 5, 19, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(4 * time.Second)
	now := createdAt.Add(12 * time.Second)
	task := model.Task{
		Status:    model.TaskFailed,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}

	if got := responseElapsedMS(task, now); got != 4000 {
		t.Fatalf("elapsed = %d, want 4000", got)
	}
}
