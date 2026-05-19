package service

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/rs/zerolog"

	"newapi-image-task-go/internal/config"
	"newapi-image-task-go/internal/model"
	"newapi-image-task-go/internal/util"
)

type TaskStore interface {
	Create(context.Context, model.Task) error
	Get(context.Context, string) (model.Task, error)
	UpdateProcessing(context.Context, string, time.Time, time.Time) error
	MarkSuccess(context.Context, string, string, string, model.NormalizedUsage, string, time.Time) error
	MarkFailed(context.Context, string, string, time.Time) error
	MarkExpired(context.Context, string, string, time.Time) error
	RequeueActive(context.Context, time.Time) ([]string, error)
	DeleteExpired(context.Context, time.Time) ([]model.Task, error)
}

type UpstreamClient interface {
	GenerateOnce(context.Context, model.CreateTaskRequest, string) (model.NormalizedResult, []byte, error)
	FetchModels(context.Context, string, string) ([]byte, error)
}

type ImageSaver interface {
	SaveImages(context.Context, string, []model.NormalizedImage) ([]model.StoredImage, error)
	DeleteImages([]model.StoredImage) error
}

type TaskService struct {
	cfg    config.Config
	store  TaskStore
	client UpstreamClient
	images ImageSaver
	logger zerolog.Logger
}

func NewTaskService(cfg config.Config, store TaskStore, client UpstreamClient, images ImageSaver, logger zerolog.Logger) *TaskService {
	return &TaskService{cfg: cfg, store: store, client: client, images: images, logger: logger}
}

func (s *TaskService) CreateTask(ctx context.Context, req model.CreateTaskRequest, clientIP, userAgent string) (model.Task, error) {
	req = s.normalizeRequest(req)
	if err := ValidateCreateTaskRequest(req, TaskInputLimits{
		MaxInputImages: s.cfg.MaxInputImages,
		MaxImageBytes:  s.cfg.MaxImageBytes,
		MaxTokens:      s.cfg.MaxMaxTokens,
	}); err != nil {
		return model.Task{}, err
	}
	if err := ValidateAPIBase(req.APIBase, s.cfg.AllowedNewAPIHosts, s.cfg.AllowAnyNewAPIHost); err != nil {
		return model.Task{}, err
	}
	normalizedBase, err := NormalizeAPIBase(req.APIBase)
	if err != nil {
		return model.Task{}, err
	}
	req.APIBase = normalizedBase
	taskID, err := util.NewTaskID()
	if err != nil {
		return model.Task{}, err
	}
	encrypted, err := EncryptSecret(req.APIKey, s.cfg.AppSecret)
	if err != nil {
		return model.Task{}, err
	}
	task := model.Task{
		ID:              taskID,
		Status:          model.TaskQueued,
		Mode:            req.Mode,
		Model:           req.Model,
		APIBase:         req.APIBase,
		EncryptedAPIKey: encrypted,
		PromptPreview:   preview(req.Prompt, 200),
		PromptFull:      req.Prompt,
		RequestJSON:     requestJSON(redactRequestSecret(req)),
		ImageConfigJSON: requestJSON(req.ImageConfig),
		ClientIP:        clientIP,
		UserAgent:       userAgent,
		UserID:          req.User,
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
		ExpiresAt:       time.Now().UTC().Add(s.cfg.TaskTTL),
	}
	if err := s.store.Create(ctx, task); err != nil {
		return model.Task{}, err
	}
	return task, nil
}

func redactRequestSecret(req model.CreateTaskRequest) model.CreateTaskRequest {
	req.APIKey = ""
	return req
}

func (s *TaskService) ProcessTask(ctx context.Context, taskID string) error {
	task, err := s.store.Get(ctx, taskID)
	if err != nil {
		return mapTaskLookupError(err)
	}
	now := time.Now().UTC()
	if !task.ExpiresAt.After(now) {
		err := NewAppError(410, "TASK_EXPIRED", "task expired")
		if markErr := s.store.MarkExpired(ctx, taskID, taskErrorJSON(err.Message, err.Code, ""), now); markErr != nil {
			return markErr
		}
		s.logTask(task, model.CreateTaskRequest{}, model.TaskExpired, model.NormalizedUsage{}, err, time.Since(now))
		return err
	}
	if err := s.store.UpdateProcessing(ctx, taskID, now, now); err != nil {
		return err
	}
	task.StartedAt = &now
	req, err := s.decodeRequest(task)
	if err != nil {
		return s.failTask(ctx, task, model.CreateTaskRequest{}, err)
	}
	apiKey, err := DecryptSecret(task.EncryptedAPIKey, s.cfg.AppSecret)
	if err != nil {
		return s.failTask(ctx, task, req, err)
	}
	return s.runTask(ctx, task, req, apiKey)
}

func (s *TaskService) GetTask(ctx context.Context, taskID string) (model.Task, error) {
	task, err := s.store.Get(ctx, taskID)
	if err != nil {
		return model.Task{}, mapTaskLookupError(err)
	}
	return task, nil
}

func (s *TaskService) GetImage(ctx context.Context, taskID string, index int) (string, string, error) {
	task, err := s.store.Get(ctx, taskID)
	if err != nil {
		return "", "", mapTaskLookupError(err)
	}
	images := parseStoredImagePaths(task.ImagePathsJSON)
	if index < 0 || index >= len(images) {
		return "", "", NewAppError(404, "IMAGE_NOT_FOUND", "image not found")
	}
	return images[index].Path, images[index].MimeType, nil
}

func (s *TaskService) Requeue(ctx context.Context) ([]string, error) {
	return s.store.RequeueActive(ctx, time.Now().UTC())
}

func (s *TaskService) FetchModels(ctx context.Context, req model.ModelRequest) ([]byte, error) {
	if strings.TrimSpace(req.APIBase) == "" {
		return nil, NewAppError(400, "INVALID_REQUEST", "apiBase is required")
	}
	if strings.TrimSpace(req.APIKey) == "" {
		return nil, NewAppError(400, "INVALID_REQUEST", "apiKey is required")
	}
	if err := ValidateAPIBase(req.APIBase, s.cfg.AllowedNewAPIHosts, s.cfg.AllowAnyNewAPIHost); err != nil {
		return nil, err
	}
	return s.client.FetchModels(ctx, req.APIBase, req.APIKey)
}

func (s *TaskService) CleanupExpired(ctx context.Context) error {
	expired, err := s.store.DeleteExpired(ctx, time.Now().UTC())
	if err != nil {
		return err
	}
	removed := make([]model.StoredImage, 0)
	for _, task := range expired {
		removed = append(removed, parseStoredImagePaths(task.ImagePathsJSON)...)
	}
	return s.images.DeleteImages(removed)
}

func (s *TaskService) normalizeRequest(req model.CreateTaskRequest) model.CreateTaskRequest {
	if req.N == 0 {
		req.N = 1
	}
	if req.MaxTokens == 0 {
		req.MaxTokens = s.cfg.DefaultMaxTokens
	}
	if req.ResponseFormat == "" {
		req.ResponseFormat = "url"
	}
	return req
}

func (s *TaskService) decodeRequest(task model.Task) (model.CreateTaskRequest, error) {
	var req model.CreateTaskRequest
	if err := json.Unmarshal([]byte(task.RequestJSON), &req); err != nil {
		return model.CreateTaskRequest{}, err
	}
	req.APIBase = task.APIBase
	req.Model = task.Model
	req.Mode = task.Mode
	req.Prompt = task.PromptFull
	return req, nil
}

func preview(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit])
}
