package app

import (
	"net/http"

	"github.com/rs/zerolog"

	"newapi-image-task-go/internal/config"
	"newapi-image-task-go/internal/handler"
	"newapi-image-task-go/internal/middleware"
	"newapi-image-task-go/internal/queue"
	"newapi-image-task-go/internal/service"
)

func NewRouter(cfg config.Config, tasks *service.TaskService, queue *queue.Queue, logger zerolog.Logger) http.Handler {
	mux := http.NewServeMux()
	limiter := middleware.NewRateLimiter(cfg.RateLimitTasksPerMinute)
	healthHandler := handler.NewHealthHandler()
	taskHandler := handler.NewTaskHandler(tasks, queue, limiter, cfg.MaxBodyBytes)
	modelHandler := handler.NewModelHandler(tasks, cfg.MaxBodyBytes)
	staticHandler := handler.NewStaticHandler(cfg.PublicDir)

	mux.HandleFunc("GET /health", healthHandler.Handle)
	mux.HandleFunc("POST /api/tasks", taskHandler.Create)
	mux.HandleFunc("GET /api/tasks/{taskId}", taskHandler.Get)
	mux.HandleFunc("GET /api/tasks/{taskId}/images/{index}", taskHandler.Image)
	mux.HandleFunc("POST /api/models", modelHandler.Fetch)
	mux.Handle("GET /", staticHandler)

	withRecover := middleware.Recover(logger, mux)
	withCORS := middleware.CORS(middleware.CORSConfig{
		AllowAll:       cfg.CORSAllowAll,
		AllowedOrigins: cfg.CORSAllowedOrigins,
	}, withRecover)
	return middleware.Logger(logger, withCORS)
}
