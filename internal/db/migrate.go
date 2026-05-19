package db

import (
	"context"
	"database/sql"
)

const tasksSchema = `
CREATE TABLE IF NOT EXISTS tasks (
  id TEXT PRIMARY KEY,
  status TEXT NOT NULL,
  mode TEXT NOT NULL,
  model TEXT NOT NULL,
  api_base TEXT NOT NULL,
  encrypted_api_key TEXT,
  prompt_preview TEXT,
  prompt_full TEXT,
  request_json TEXT,
  image_config_json TEXT,
  result_json TEXT,
  raw_usage_json TEXT,
  error_json TEXT,
  input_tokens INTEGER DEFAULT 0,
  output_tokens INTEGER DEFAULT 0,
  total_tokens INTEGER DEFAULT 0,
  image_paths_json TEXT,
  client_ip TEXT,
  user_agent TEXT,
  user_id TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  started_at TEXT,
  finished_at TEXT,
  expires_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_created_at ON tasks(created_at);
CREATE INDEX IF NOT EXISTS idx_tasks_expires_at ON tasks(expires_at);
`

func Migrate(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, tasksSchema)
	return err
}
