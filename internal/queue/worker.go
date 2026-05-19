package queue

import "context"

func (q *Queue) runWorker(ctx context.Context, workerID int) {
	defer q.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case taskID := <-q.jobs:
			q.process(taskID, workerID)
		}
	}
}

func (q *Queue) process(taskID string, workerID int) {
	err := q.processor.ProcessTask(context.Background(), taskID)
	if err != nil {
		q.logger.Error().Err(err).Str("task_id", taskID).Int("worker_id", workerID).Msg("task failed")
		return
	}
	q.logger.Info().Str("task_id", taskID).Int("worker_id", workerID).Msg("task finished")
}
