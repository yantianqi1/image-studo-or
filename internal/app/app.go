package app

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/rs/zerolog"

	"newapi-image-task-go/internal/config"
	"newapi-image-task-go/internal/db"
	"newapi-image-task-go/internal/queue"
	"newapi-image-task-go/internal/repository"
	"newapi-image-task-go/internal/service"
)

const shutdownTimeout = 10 * time.Second

type App struct {
	Config config.Config
	DB     *sql.DB
	Queue  *queue.Queue
	Server *http.Server
}

func New(ctx context.Context, cfg config.Config, logger zerolog.Logger) (*App, error) {
	database, err := db.Open(cfg.DBPath)
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(ctx, database); err != nil {
		_ = database.Close()
		return nil, err
	}
	repo := repository.NewTaskRepository(database)
	client := service.NewNewAPIClient(cfg.TaskTimeout)
	storage := service.NewLocalImageStorage(cfg.ImagesDir, cfg.TaskTimeout)
	tasks := service.NewTaskService(cfg, repo, client, storage, logger)
	taskQueue := queue.NewQueue(cfg.WorkerConcurrency, tasks, logger)
	if err := enqueuePersisted(ctx, tasks, taskQueue); err != nil {
		_ = database.Close()
		return nil, err
	}
	cleanup := service.NewCleanupService(tasks, logger)
	cleanup.Start(ctx)
	taskQueue.Start(ctx)
	server := &http.Server{Addr: cfg.Address(), Handler: NewRouter(cfg, tasks, taskQueue, logger)}
	return &App{Config: cfg, DB: database, Queue: taskQueue, Server: server}, nil
}

func (a *App) Shutdown(ctx context.Context) error {
	shutdownCtx, cancel := context.WithTimeout(ctx, shutdownTimeout)
	defer cancel()
	if err := a.Server.Shutdown(shutdownCtx); err != nil {
		return err
	}
	return a.DB.Close()
}

func enqueuePersisted(ctx context.Context, tasks *service.TaskService, q *queue.Queue) error {
	ids, err := tasks.Requeue(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		q.Enqueue(id)
	}
	return nil
}
