package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"newapi-image-task-go/internal/model"
)

func (s *TaskService) runTask(ctx context.Context, task model.Task, req model.CreateTaskRequest, apiKey string) error {
	allImages := make([]model.NormalizedImage, 0)
	rawUsages := make([]any, 0, req.N)
	rawResponses := make([]json.RawMessage, 0)
	usage := model.NormalizedUsage{}
	usageMissing := false
	for attempt := 0; attempt < req.N; attempt++ {
		result, rawBody, err := s.client.GenerateOnce(ctx, req, apiKey)
		if err != nil {
			return s.failTask(ctx, task, req, err)
		}
		allImages = append(allImages, result.Images...)
		rawUsages = append(rawUsages, result.RawUsage)
		usage.InputTokens += result.Usage.InputTokens
		usage.OutputTokens += result.Usage.OutputTokens
		usage.TotalTokens += result.Usage.TotalTokens
		usageMissing = usageMissing || result.UsageMissing
		if s.cfg.SaveUpstreamResponse && len(rawBody) > 0 {
			rawResponses = append(rawResponses, json.RawMessage(append([]byte(nil), rawBody...)))
		}
	}
	stored, err := s.images.SaveImages(ctx, task.ID, allImages)
	if err != nil {
		return s.failTask(ctx, task, req, err)
	}
	now := time.Now().UTC()
	resultJSON := buildResultJSON(task.ID, stored, usage, usageMissing, rawUsages, rawResponses)
	rawUsageJSON := requestJSON(rawUsages)
	err = s.store.MarkSuccess(ctx, task.ID, resultJSON, rawUsageJSON, usage, requestJSON(stored), now)
	if err == nil {
		s.logTask(task, req, model.TaskSuccess, usage, nil, elapsedFromTask(task))
	}
	return err
}

func (s *TaskService) failTask(ctx context.Context, task model.Task, req model.CreateTaskRequest, err error) error {
	now := time.Now().UTC()
	appErr := normalizeError(err)
	errorJSON := requestJSON(model.TaskErrorEnvelope{Error: model.TaskError{
		Message: appErr.Message,
		Code:    appErr.Code,
		Detail:  appErr.Detail,
	}})
	if markErr := s.store.MarkFailed(ctx, task.ID, errorJSON, now); markErr != nil {
		return markErr
	}
	s.logTask(task, req, model.TaskFailed, model.NormalizedUsage{}, appErr, elapsedFromTask(task))
	return appErr
}

func (s *TaskService) logTask(task model.Task, req model.CreateTaskRequest, status string, usage model.NormalizedUsage, appErr *AppError, elapsed time.Duration) {
	event := s.logger.Info()
	message := "task completed"
	if appErr != nil {
		event = s.logger.Error().Str("error_code", appErr.Code).Str("error_message", appErr.Message)
		message = "task failed"
	}
	event.Str("task_id", task.ID).
		Str("status", status).
		Str("mode", task.Mode).
		Str("model", task.Model).
		Str("api_base", task.APIBase).
		Str("prompt_preview", task.PromptPreview).
		Int("input_image_count", len(req.Images)).
		Int("n", req.N).
		Int("max_tokens", req.MaxTokens).
		Int64("elapsed_ms", elapsed.Milliseconds()).
		Int("input_tokens", usage.InputTokens).
		Int("output_tokens", usage.OutputTokens).
		Int("total_tokens", usage.TotalTokens).
		Str("client_ip", task.ClientIP).
		Str("user_agent", task.UserAgent).
		Msg(message)
}

func elapsedFromTask(task model.Task) time.Duration {
	if task.StartedAt != nil {
		return time.Since(*task.StartedAt)
	}
	return time.Since(task.CreatedAt)
}

func normalizeError(err error) *AppError {
	if appErr, ok := err.(*AppError); ok {
		return appErr
	}
	return NewAppErrorDetail(500, "SERVER_ERROR", "server error", err.Error())
}

func mapTaskLookupError(err error) error {
	if err == sql.ErrNoRows {
		return NewAppError(404, "TASK_NOT_FOUND", "task not found")
	}
	return err
}

func buildResultJSON(taskID string, stored []model.StoredImage, usage model.NormalizedUsage, usageMissing bool, rawUsages []any, rawResponses []json.RawMessage) string {
	payload := map[string]any{
		"task_id":       taskID,
		"images":        stored,
		"usage":         usage,
		"usage_missing": usageMissing,
		"raw_usage":     rawUsages,
	}
	if len(rawResponses) > 0 {
		payload["raw_upstream"] = rawResponses
	}
	return requestJSON(payload)
}
