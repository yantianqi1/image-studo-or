package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"newapi-image-task-go/internal/config"
	"newapi-image-task-go/internal/model"
)

func TestCreateTaskDoesNotStorePlainAPIKey(t *testing.T) {
	t.Parallel()
	store := &captureStore{}
	cfg := config.Config{
		AllowedNewAPIHosts: []string{"api2.opcl.cloud"},
		AppSecret:          "0123456789abcdef0123456789abcdef",
		TaskTTL:            time.Hour,
		DefaultMaxTokens:   12000,
		MaxMaxTokens:       65536,
		MaxInputImages:     8,
		MaxImageBytes:      15 * 1024 * 1024,
	}
	svc := NewTaskService(cfg, store, nil, nil, zerolog.Nop())
	_, err := svc.CreateTask(context.Background(), model.CreateTaskRequest{
		APIBase:     "https://api2.opcl.cloud/v1",
		APIKey:      "sk-secret-value",
		Model:       "openai/gpt-5.4-image-2",
		Mode:        model.ModeTxt2Img,
		Prompt:      "test prompt",
		ImageConfig: map[string]any{"size": "1024x1024"},
	}, "127.0.0.2", "test")
	if err != nil {
		t.Fatalf("CreateTask error: %v", err)
	}
	if strings.Contains(store.task.RequestJSON, "sk-secret-value") {
		t.Fatalf("request_json leaked api key: %s", store.task.RequestJSON)
	}
	if store.task.EncryptedAPIKey == "" || strings.Contains(store.task.EncryptedAPIKey, "sk-secret-value") {
		t.Fatalf("encrypted api key invalid: %q", store.task.EncryptedAPIKey)
	}
	plain, err := DecryptSecret(store.task.EncryptedAPIKey, cfg.AppSecret)
	if err != nil {
		t.Fatalf("DecryptSecret error: %v", err)
	}
	if plain != "sk-secret-value" {
		t.Fatalf("decrypted key = %q", plain)
	}
}

type captureStore struct {
	task model.Task
}

func (s *captureStore) Create(_ context.Context, task model.Task) error {
	s.task = task
	return nil
}

func (s *captureStore) Get(context.Context, string) (model.Task, error) { panic("not implemented") }
func (s *captureStore) UpdateProcessing(context.Context, string, time.Time, time.Time) error {
	panic("not implemented")
}
func (s *captureStore) MarkSuccess(context.Context, string, string, string, model.NormalizedUsage, string, time.Time) error {
	panic("not implemented")
}
func (s *captureStore) MarkFailed(context.Context, string, string, time.Time) error {
	panic("not implemented")
}
func (s *captureStore) MarkExpired(context.Context, string, string, time.Time) error {
	panic("not implemented")
}
func (s *captureStore) RequeueActive(context.Context, time.Time) ([]string, error) {
	panic("not implemented")
}
func (s *captureStore) DeleteExpired(context.Context, time.Time) ([]model.Task, error) {
	panic("not implemented")
}
