package service

import (
	"encoding/json"
	"fmt"
	"time"

	"newapi-image-task-go/internal/model"
	"newapi-image-task-go/internal/util"
)

func (s *TaskService) BuildTaskResponse(task model.Task) (model.TaskResponse, error) {
	response := model.TaskResponse{
		TaskID:    task.ID,
		Status:    task.Status,
		CreatedAt: util.FormatTime(task.CreatedAt),
		UpdatedAt: util.FormatTime(task.UpdatedAt),
		ElapsedMS: responseElapsedMS(task, time.Now().UTC()),
		Model:     task.Model,
	}
	if task.Status == model.TaskSuccess {
		response.Data = parseStoredImages(task.ID, task.ImagePathsJSON)
		response.Usage = taskUsage(task)
		response.RawUsage = parseRawJSON(task.RawUsageJSON)
		response.UsageMissing = parseUsageMissing(task.ResultJSON)
	}
	if task.Status == model.TaskFailed || task.Status == model.TaskExpired {
		response.Error = parseTaskError(task.ErrorJSON)
	}
	if task.Status == model.TaskQueued {
		response.Message = "正在排队..."
	}
	if task.Status == model.TaskProcessing {
		response.Message = "正在生成图片..."
	}
	return response, nil
}

func taskUsage(task model.Task) *model.TaskUsage {
	return &model.TaskUsage{
		InputTokens:  task.InputTokens,
		OutputTokens: task.OutputTokens,
		TotalTokens:  task.TotalTokens,
	}
}

func parseTaskError(value string) *model.TaskError {
	if value == "" {
		return nil
	}
	var envelope model.TaskErrorEnvelope
	if err := json.Unmarshal([]byte(value), &envelope); err != nil {
		return &model.TaskError{Message: value, Code: "SERVER_ERROR"}
	}
	return &envelope.Error
}

func parseRawJSON(value string) any {
	if value == "" {
		return nil
	}
	var payload any
	if err := json.Unmarshal([]byte(value), &payload); err != nil {
		return value
	}
	return payload
}

func parseUsageMissing(value string) bool {
	if value == "" {
		return false
	}
	var payload struct {
		UsageMissing bool `json:"usage_missing"`
	}
	if err := json.Unmarshal([]byte(value), &payload); err != nil {
		return false
	}
	return payload.UsageMissing
}

func parseStoredImages(taskID string, raw string) []model.TaskDataItem {
	items := parseStoredImagePaths(raw)
	result := make([]model.TaskDataItem, 0, len(items))
	for index, item := range items {
		result = append(result, model.TaskDataItem{
			URL:      fmt.Sprintf("/api/tasks/%s/images/%d", taskID, index),
			B64JSON:  nil,
			MimeType: item.MimeType,
		})
	}
	return result
}

func parseStoredImagePaths(raw string) []model.StoredImage {
	if raw == "" {
		return nil
	}
	var items []model.StoredImage
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil
	}
	return items
}

func responseElapsedMS(task model.Task, now time.Time) int64 {
	endAt := task.UpdatedAt
	if task.Status == model.TaskQueued || task.Status == model.TaskProcessing {
		endAt = now
	}
	if endAt.Before(task.CreatedAt) {
		return 0
	}
	return endAt.Sub(task.CreatedAt).Milliseconds()
}
