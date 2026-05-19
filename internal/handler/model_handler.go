package handler

import (
	"encoding/json"
	"net/http"

	"newapi-image-task-go/internal/model"
	"newapi-image-task-go/internal/service"
)

type ModelHandler struct {
	tasks        *service.TaskService
	maxBodyBytes int64
}

func NewModelHandler(tasks *service.TaskService, maxBodyBytes int64) *ModelHandler {
	return &ModelHandler{tasks: tasks, maxBodyBytes: maxBodyBytes}
}

func (h *ModelHandler) Fetch(w http.ResponseWriter, r *http.Request) {
	var req model.ModelRequest
	r.Body = http.MaxBytesReader(w, r.Body, h.maxBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, service.NewAppErrorDetail(400, "INVALID_REQUEST", "invalid json body", err.Error()))
		return
	}
	raw, err := h.tasks.FetchModels(r.Context(), req)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}
