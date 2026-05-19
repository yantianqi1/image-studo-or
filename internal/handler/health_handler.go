package handler

import (
	"net/http"
	"time"

	"newapi-image-task-go/internal/config"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Handle(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"version": config.Version,
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}
