package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"newapi-image-task-go/internal/db"
	"newapi-image-task-go/internal/model"
)

func TestGetQueuedTaskAllowsEmptyLifecycleTimes(t *testing.T) {
	t.Parallel()
	database := openTestDB(t)
	repo := NewTaskRepository(database)
	now := time.Date(2026, 5, 19, 12, 0, 0, 0, time.UTC)
	task := model.Task{
		ID:              "task_test",
		Status:          model.TaskQueued,
		Mode:            model.ModeTxt2Img,
		Model:           "openai/gpt-5.4-image-2",
		APIBase:         "https://api2.opcl.cloud/v1",
		PromptPreview:   "test",
		PromptFull:      "test",
		RequestJSON:     "{}",
		ImageConfigJSON: "{}",
		CreatedAt:       now,
		UpdatedAt:       now,
		ExpiresAt:       now.Add(time.Hour),
	}
	if err := repo.Create(context.Background(), task); err != nil {
		t.Fatalf("Create error: %v", err)
	}
	got, err := repo.Get(context.Background(), task.ID)
	if err != nil {
		t.Fatalf("Get error: %v", err)
	}
	if got.StartedAt != nil || got.FinishedAt != nil {
		t.Fatalf("lifecycle times = %v/%v, want nil", got.StartedAt, got.FinishedAt)
	}
}

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	database, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	if err := db.Migrate(context.Background(), database); err != nil {
		t.Fatal(err)
	}
	return database
}
