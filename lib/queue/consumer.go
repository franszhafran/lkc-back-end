package queue

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/franszhafran/lkc-back-end/lib/log"
)

type MessageHandler func(documentID uuid.UUID) error

func (c *RabbitMQClient) Consume(handler MessageHandler) error {
	msgs, err := c.channel.Consume(
		c.queue,
		"",
		false, // manual ack
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	log.Info(fmt.Sprintf("Worker started, consuming from queue: %s", c.queue))

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			var msg DocumentProcessingMessage
			if err := json.Unmarshal(d.Body, &msg); err != nil {
				log.Error(err, "Failed to unmarshal message")
				d.Nack(false, false)
				continue
			}

			log.Info(fmt.Sprintf("Processing document: %s", msg.DocumentID))

			if err := handler(msg.DocumentID); err != nil {
				log.Error(err, fmt.Sprintf("Failed to process document %s", msg.DocumentID))

				// Check retry count from headers
				retryCount := int32(0)
				hasXDeathHeader := d.Headers != nil && d.Headers["x-death"] != nil
				if hasXDeathHeader {
					if xDeath, ok := d.Headers["x-death"].([]interface{}); ok && len(xDeath) > 0 {
						if death, ok := xDeath[0].(amqp.Table); ok {
							if count, ok := death["count"].(int64); ok {
								retryCount = int32(count)
							}
						}
					}
				}

				const maxRetries = 3
				shouldRequeue := retryCount < maxRetries
				if shouldRequeue {
					log.Info(fmt.Sprintf("Requeuing document %s (retry %d/%d)", msg.DocumentID, retryCount+1, maxRetries))
					d.Nack(false, true) // requeue
				} else {
					log.Error(fmt.Errorf("max retries exceeded"), fmt.Sprintf("Moving document %s to DLQ after %d retries", msg.DocumentID, retryCount))
					d.Nack(false, false) // send to DLQ (no requeue)
				}
			} else {
				log.Info(fmt.Sprintf("Successfully processed document: %s", msg.DocumentID))
				d.Ack(false)
			}
		}
	}()

	log.Info("Worker is waiting for messages. Press CTRL+C to exit.")
	<-forever

	return nil
}
