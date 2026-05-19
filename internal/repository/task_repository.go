package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"newapi-image-task-go/internal/model"
	"newapi-image-task-go/internal/util"
)

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(ctx context.Context, task model.Task) error {
	_, err := r.db.ExecContext(ctx, `
INSERT INTO tasks (
	id, status, mode, model, api_base, encrypted_api_key, prompt_preview, prompt_full,
	request_json, image_config_json, result_json, raw_usage_json, error_json,
	input_tokens, output_tokens, total_tokens, image_paths_json, client_ip, user_agent,
	user_id, created_at, updated_at, started_at, finished_at, expires_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		task.ID, task.Status, task.Mode, task.Model, task.APIBase, nullable(task.EncryptedAPIKey),
		task.PromptPreview, task.PromptFull, task.RequestJSON, task.ImageConfigJSON,
		task.ResultJSON, task.RawUsageJSON, task.ErrorJSON, task.InputTokens, task.OutputTokens,
		task.TotalTokens, task.ImagePathsJSON, task.ClientIP, task.UserAgent, task.UserID,
		util.FormatTime(task.CreatedAt), util.FormatTime(task.UpdatedAt), nullableTime(task.StartedAt),
		nullableTime(task.FinishedAt), util.FormatTime(task.ExpiresAt))
	return err
}

func (r *TaskRepository) Get(ctx context.Context, id string) (model.Task, error) {
	row := r.db.QueryRowContext(ctx, `
SELECT id, status, mode, model, api_base, COALESCE(encrypted_api_key, ''), COALESCE(prompt_preview, ''),
	COALESCE(prompt_full, ''), COALESCE(request_json, ''), COALESCE(image_config_json, ''),
	COALESCE(result_json, ''), COALESCE(raw_usage_json, ''), COALESCE(error_json, ''),
	input_tokens, output_tokens, total_tokens, COALESCE(image_paths_json, ''),
	COALESCE(client_ip, ''), COALESCE(user_agent, ''), COALESCE(user_id, ''),
	created_at, updated_at, COALESCE(started_at, ''), COALESCE(finished_at, ''), expires_at
FROM tasks WHERE id = ?`, id)
	return scanTask(row)
}

func (r *TaskRepository) UpdateProcessing(ctx context.Context, id string, startedAt time.Time, updatedAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE tasks SET status = ?, started_at = ?, updated_at = ? WHERE id = ?`,
		model.TaskProcessing, util.FormatTime(startedAt), util.FormatTime(updatedAt), id)
	return err
}

func (r *TaskRepository) MarkSuccess(ctx context.Context, id string, resultJSON string, rawUsageJSON string, usage model.NormalizedUsage, imagePathsJSON string, finishedAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE tasks SET status = ?, result_json = ?, raw_usage_json = ?, error_json = NULL,
	input_tokens = ?, output_tokens = ?, total_tokens = ?, image_paths_json = ?, encrypted_api_key = NULL,
	finished_at = ?, updated_at = ? WHERE id = ?`,
		model.TaskSuccess, resultJSON, rawUsageJSON, usage.InputTokens, usage.OutputTokens, usage.TotalTokens,
		imagePathsJSON, util.FormatTime(finishedAt), util.FormatTime(finishedAt), id)
	return err
}

func (r *TaskRepository) MarkFailed(ctx context.Context, id string, errorJSON string, finishedAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE tasks SET status = ?, error_json = ?, encrypted_api_key = NULL, finished_at = ?, updated_at = ? WHERE id = ?`,
		model.TaskFailed, errorJSON, util.FormatTime(finishedAt), util.FormatTime(finishedAt), id)
	return err
}

func (r *TaskRepository) MarkExpired(ctx context.Context, id string, errorJSON string, finishedAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE tasks SET status = ?, error_json = ?, encrypted_api_key = NULL, finished_at = ?, updated_at = ? WHERE id = ?`,
		model.TaskExpired, errorJSON, util.FormatTime(finishedAt), util.FormatTime(finishedAt), id)
	return err
}

func (r *TaskRepository) RequeueActive(ctx context.Context, now time.Time) ([]string, error) {
	_, err := r.db.ExecContext(ctx, `
UPDATE tasks SET status = ? WHERE status = ? AND expires_at > ?`,
		model.TaskQueued, model.TaskProcessing, util.FormatTime(now))
	if err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT id FROM tasks WHERE status = ? AND expires_at > ? ORDER BY created_at ASC`,
		model.TaskQueued, util.FormatTime(now))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *TaskRepository) DeleteExpired(ctx context.Context, now time.Time) ([]model.Task, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT id, status, mode, model, api_base, COALESCE(encrypted_api_key, ''), COALESCE(prompt_preview, ''),
	COALESCE(prompt_full, ''), COALESCE(request_json, ''), COALESCE(image_config_json, ''),
	COALESCE(result_json, ''), COALESCE(raw_usage_json, ''), COALESCE(error_json, ''),
	input_tokens, output_tokens, total_tokens, COALESCE(image_paths_json, ''),
	COALESCE(client_ip, ''), COALESCE(user_agent, ''), COALESCE(user_id, ''),
	created_at, updated_at, COALESCE(started_at, ''), COALESCE(finished_at, ''), expires_at
FROM tasks WHERE expires_at < ?`, util.FormatTime(now))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var expired []model.Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		expired = append(expired, task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, task := range expired {
		if _, err := r.db.ExecContext(ctx, `DELETE FROM tasks WHERE id = ?`, task.ID); err != nil {
			return nil, err
		}
	}
	return expired, nil
}

func scanTask(scanner interface {
	Scan(dest ...any) error
}) (model.Task, error) {
	var task model.Task
	var createdAt, updatedAt, expiresAt string
	var startedAt, finishedAt, encryptedAPIKey string
	err := scanner.Scan(
		&task.ID, &task.Status, &task.Mode, &task.Model, &task.APIBase, &encryptedAPIKey,
		&task.PromptPreview, &task.PromptFull, &task.RequestJSON, &task.ImageConfigJSON,
		&task.ResultJSON, &task.RawUsageJSON, &task.ErrorJSON, &task.InputTokens,
		&task.OutputTokens, &task.TotalTokens, &task.ImagePathsJSON, &task.ClientIP,
		&task.UserAgent, &task.UserID, &createdAt, &updatedAt, &startedAt,
		&finishedAt, &expiresAt,
	)
	if err != nil {
		return model.Task{}, err
	}
	task.EncryptedAPIKey = encryptedAPIKey
	task.CreatedAt, err = util.ParseTime(createdAt)
	if err != nil {
		return model.Task{}, fmt.Errorf("parse created_at: %w", err)
	}
	task.UpdatedAt, err = util.ParseTime(updatedAt)
	if err != nil {
		return model.Task{}, fmt.Errorf("parse updated_at: %w", err)
	}
	task.ExpiresAt, err = util.ParseTime(expiresAt)
	if err != nil {
		return model.Task{}, fmt.Errorf("parse expires_at: %w", err)
	}
	if startedAt != "" {
		t, err := util.ParseTime(startedAt)
		if err != nil {
			return model.Task{}, fmt.Errorf("parse started_at: %w", err)
		}
		task.StartedAt = &t
	}
	if finishedAt != "" {
		t, err := util.ParseTime(finishedAt)
		if err != nil {
			return model.Task{}, fmt.Errorf("parse finished_at: %w", err)
		}
		task.FinishedAt = &t
	}
	return task, nil
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func nullableTime(value *time.Time) any {
	if value == nil {
		return nil
	}
	return util.FormatTime(*value)
}
