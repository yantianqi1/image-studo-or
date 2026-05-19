package service

import (
	"context"
	"time"

	"github.com/rs/zerolog"
)

const cleanupInterval = time.Hour

type CleanupService struct {
	tasks  *TaskService
	logger zerolog.Logger
}

func NewCleanupService(tasks *TaskService, logger zerolog.Logger) *CleanupService {
	return &CleanupService{tasks: tasks, logger: logger}
}

func (s *CleanupService) Start(ctx context.Context) {
	go s.loop(ctx)
}

func (s *CleanupService) loop(ctx context.Context) {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.tasks.CleanupExpired(context.Background()); err != nil {
				s.logger.Error().Err(err).Msg("cleanup failed")
			}
		}
	}
}
