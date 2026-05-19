package handler

import (
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"

	"newapi-image-task-go/internal/middleware"
	"newapi-image-task-go/internal/model"
	"newapi-image-task-go/internal/queue"
	"newapi-image-task-go/internal/service"
)

type TaskHandler struct {
	tasks        *service.TaskService
	queue        *queue.Queue
	limiter      *middleware.RateLimiter
	maxBodyBytes int64
}

func NewTaskHandler(tasks *service.TaskService, queue *queue.Queue, limiter *middleware.RateLimiter, maxBodyBytes int64) *TaskHandler {
	return &TaskHandler{tasks: tasks, queue: queue, limiter: limiter, maxBodyBytes: maxBodyBytes}
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if !h.limiter.Allow(ip) {
		writeError(w, service.NewAppError(429, "RATE_LIMITED", "rate limited"))
		return
	}
	var req model.CreateTaskRequest
	r.Body = http.MaxBytesReader(w, r.Body, h.maxBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, service.NewAppErrorDetail(400, "INVALID_REQUEST", "invalid json body", err.Error()))
		return
	}
	task, err := h.tasks.CreateTask(r.Context(), req, ip, r.UserAgent())
	if err != nil {
		writeError(w, err)
		return
	}
	h.queue.Enqueue(task.ID)
	writeJSON(w, http.StatusOK, model.CreateTaskResponse{
		TaskID:  task.ID,
		Status:  task.Status,
		PollURL: "/api/tasks/" + task.ID,
	})
}

func (h *TaskHandler) Get(w http.ResponseWriter, r *http.Request) {
	task, err := h.tasks.GetTask(r.Context(), r.PathValue("taskId"))
	if err != nil {
		writeError(w, err)
		return
	}
	response, err := h.tasks.BuildTaskResponse(task)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *TaskHandler) Image(w http.ResponseWriter, r *http.Request) {
	index, err := strconv.Atoi(r.PathValue("index"))
	if err != nil {
		writeError(w, service.NewAppError(404, "IMAGE_NOT_FOUND", "image not found"))
		return
	}
	path, mimeType, err := h.tasks.GetImage(r.Context(), r.PathValue("taskId"), index)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, path)
}

func clientIP(r *http.Request) string {
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		return strings.TrimSpace(strings.Split(forwarded, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
