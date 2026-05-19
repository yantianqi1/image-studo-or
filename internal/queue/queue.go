package queue

import (
	"context"
	"sync"

	"github.com/rs/zerolog"
)

const queueBufferSize = 1024

type Processor interface {
	ProcessTask(context.Context, string) error
}

type Queue struct {
	jobs        chan string
	workerCount int
	processor   Processor
	logger      zerolog.Logger
	wg          sync.WaitGroup
}

func NewQueue(workerCount int, processor Processor, logger zerolog.Logger) *Queue {
	return &Queue{
		jobs:        make(chan string, queueBufferSize),
		workerCount: workerCount,
		processor:   processor,
		logger:      logger,
	}
}

func (q *Queue) Enqueue(taskID string) {
	q.jobs <- taskID
}

func (q *Queue) Start(ctx context.Context) {
	for index := 0; index < q.workerCount; index++ {
		q.wg.Add(1)
		go q.runWorker(ctx, index)
	}
}

func (q *Queue) Wait() {
	q.wg.Wait()
}
