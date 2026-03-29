package worker

import (
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/log"
	"github.com/franszhafran/lkc-back-end/lib/queue"
	"github.com/franszhafran/lkc-back-end/pkg/ingestor/processor"
)

type Worker struct {
	queueClient *queue.RabbitMQClient
	processor   *processor.DocumentProcessor
	numWorkers  int
}

func NewWorker(queueClient *queue.RabbitMQClient, processor *processor.DocumentProcessor, numWorkers int) *Worker {
	return &Worker{
		queueClient: queueClient,
		processor:   processor,
		numWorkers:  numWorkers,
	}
}

func (w *Worker) Start() error {
	log.Info(fmt.Sprintf("Starting %d worker threads...", w.numWorkers))

	var wg sync.WaitGroup
	errorChan := make(chan error, w.numWorkers)

	for i := 0; i < w.numWorkers; i++ {
		wg.Add(1)
		workerID := i + 1

		go func(id int) {
			defer wg.Done()
			log.Info(fmt.Sprintf("Worker #%d started", id))

			handler := func(documentID uuid.UUID) error {
				log.Info(fmt.Sprintf("Worker #%d processing document: %s", id, documentID))
				return w.processor.Process(documentID)
			}

			if err := w.queueClient.Consume(handler); err != nil {
				log.Error(err, fmt.Sprintf("Worker #%d failed", id))
				errorChan <- err
			}
		}(workerID)
	}

	// Wait for all workers or return first error
	go func() {
		wg.Wait()
		close(errorChan)
	}()

	// Return first error if any
	for err := range errorChan {
		if err != nil {
			return err
		}
	}

	return nil
}
