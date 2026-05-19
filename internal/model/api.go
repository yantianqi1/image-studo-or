package model

type CreateTaskResponse struct {
	TaskID  string `json:"task_id"`
	Status  string `json:"status"`
	PollURL string `json:"poll_url"`
}

type ModelRequest struct {
	APIBase string `json:"apiBase"`
	APIKey  string `json:"apiKey"`
}

type ModelItem struct {
	ID     string `json:"id"`
	Object string `json:"object"`
}

type ModelListResponse struct {
	Object string      `json:"object"`
	Data   []ModelItem `json:"data"`
}
