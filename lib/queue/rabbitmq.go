package queue

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQClient struct {
	conn     *amqp.Connection
	channel  *amqp.Channel
	queue    string
	exchange string
}

type DocumentProcessingMessage struct {
	DocumentID uuid.UUID `json:"document_id"`
	Action     string    `json:"action"`
}

func NewRabbitMQClient(url, queue, exchange string) (*RabbitMQClient, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	if err := channel.ExchangeDeclare(
		exchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		channel.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to declare exchange: %w", err)
	}

	// Declare dead letter queue
	dlqName := queue + "_dlq"
	_, err = channel.QueueDeclare(
		dlqName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		channel.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to declare dead letter queue: %w", err)
	}

	// Bind dead letter queue
	if err := channel.QueueBind(
		dlqName,
		"document.dlq",
		exchange,
		false,
		nil,
	); err != nil {
		channel.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to bind dead letter queue: %w", err)
	}

	// Declare main queue with dead letter exchange
	_, err = channel.QueueDeclare(
		queue,
		true,
		false,
		false,
		false,
		amqp.Table{
			"x-dead-letter-exchange":    exchange,
			"x-dead-letter-routing-key": "document.dlq",
		},
	)
	if err != nil {
		channel.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to declare queue: %w", err)
	}

	if err := channel.QueueBind(
		queue,
		"document.*",
		exchange,
		false,
		nil,
	); err != nil {
		channel.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to bind queue: %w", err)
	}

	return &RabbitMQClient{
		conn:     conn,
		channel:  channel,
		queue:    queue,
		exchange: exchange,
	}, nil
}

func (c *RabbitMQClient) PublishDocumentProcessing(documentID uuid.UUID) error {
	msg := DocumentProcessingMessage{
		DocumentID: documentID,
		Action:     "process",
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	return c.channel.Publish(
		c.exchange,
		"document.process",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}

func (c *RabbitMQClient) Close() error {
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
