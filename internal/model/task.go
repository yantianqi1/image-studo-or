package model

import "time"

const (
	TaskQueued     = "queued"
	TaskProcessing = "processing"
	TaskSuccess    = "success"
	TaskFailed     = "failed"
	TaskExpired    = "expired"
	ModeTxt2Img    = "txt2img"
	ModeImg2Img    = "img2img"
	ModeEdit       = "edit"
)

type CreateTaskRequest struct {
	APIBase        string                 `json:"apiBase"`
	APIKey         string                 `json:"apiKey"`
	Model          string                 `json:"model"`
	Mode           string                 `json:"mode"`
	Prompt         string                 `json:"prompt"`
	N              int                    `json:"n"`
	MaxTokens      int                    `json:"max_tokens"`
	ResponseFormat string                 `json:"response_format"`
	ImageConfig    map[string]interface{} `json:"image_config"`
	Images         []string               `json:"images"`
	User           string                 `json:"user"`
}

type Task struct {
	ID              string
	Status          string
	Mode            string
	Model           string
	APIBase         string
	EncryptedAPIKey string
	PromptPreview   string
	PromptFull      string
	RequestJSON     string
	ImageConfigJSON string
	ResultJSON      string
	RawUsageJSON    string
	ErrorJSON       string
	InputTokens     int
	OutputTokens    int
	TotalTokens     int
	ImagePathsJSON  string
	ClientIP        string
	UserAgent       string
	UserID          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	StartedAt       *time.Time
	FinishedAt      *time.Time
	ExpiresAt       time.Time
}

type NormalizedImage struct {
	B64      string `json:"b64,omitempty"`
	DataURL  string `json:"data_url,omitempty"`
	URL      string `json:"url,omitempty"`
	MimeType string `json:"mime_type"`
}

type NormalizedUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	TotalTokens  int `json:"total_tokens"`
}

type NormalizedResult struct {
	Images       []NormalizedImage `json:"images"`
	Usage        NormalizedUsage   `json:"usage"`
	RawUsage     any               `json:"raw_usage"`
	UsageMissing bool              `json:"usage_missing"`
}

type TaskError struct {
	Message string `json:"message"`
	Code    string `json:"code"`
	Detail  string `json:"detail,omitempty"`
}

type TaskErrorEnvelope struct {
	Error TaskError `json:"error"`
}

type StoredImage struct {
	Path     string `json:"path"`
	MimeType string `json:"mime_type"`
}

type TaskDataItem struct {
	URL      string `json:"url"`
	B64JSON  any    `json:"b64_json"`
	MimeType string `json:"mime_type"`
}

type TaskUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	TotalTokens  int `json:"total_tokens"`
}

type TaskResponse struct {
	TaskID       string         `json:"task_id"`
	Status       string         `json:"status"`
	Message      string         `json:"message,omitempty"`
	CreatedAt    string         `json:"created_at"`
	UpdatedAt    string         `json:"updated_at"`
	ElapsedMS    int64          `json:"elapsed_ms"`
	Model        string         `json:"model,omitempty"`
	Data         []TaskDataItem `json:"data,omitempty"`
	Usage        *TaskUsage     `json:"usage,omitempty"`
	RawUsage     any            `json:"raw_usage,omitempty"`
	UsageMissing bool           `json:"usage_missing,omitempty"`
	Error        *TaskError     `json:"error,omitempty"`
}
