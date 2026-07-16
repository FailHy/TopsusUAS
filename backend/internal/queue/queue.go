package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const queueName = "job_queue"

// Connection wraps an AMQP connection and channel for the producer side.
type Connection struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

// NewConnection dials RabbitMQ with exponential backoff retry.
// This handles Docker startup race conditions (service_healthy wait).
func NewConnection(url string) (*Connection, error) {
	const maxRetries = 10
	var conn *amqp.Connection
	var err error

	for i := 1; i <= maxRetries; i++ {
		conn, err = amqp.Dial(url)
		if err == nil {
			break
		}
		wait := time.Duration(i) * 500 * time.Millisecond
		slog.Warn("rabbitmq not ready, retrying",
			"attempt", i, "max", maxRetries, "wait", wait, "error", err)
		time.Sleep(wait)
	}
	if err != nil {
		return nil, fmt.Errorf("queue: failed to connect after %d attempts: %w", maxRetries, err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("queue: open channel: %w", err)
	}

	// Declare the durable queue once on startup.
	if err := declareQueue(ch); err != nil {
		return nil, err
	}

	slog.Info("rabbitmq connected", "queue", queueName)
	return &Connection{conn: conn, channel: ch}, nil
}

// declareQueue declares the job_queue as durable (survives broker restart).
func declareQueue(ch *amqp.Channel) error {
	_, err := ch.QueueDeclare(
		queueName, // name
		true,      // durable
		false,     // auto-delete
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		return fmt.Errorf("queue: declare %q: %w", queueName, err)
	}
	return nil
}

// Publish serialises the payload to JSON and publishes it to job_queue.
func (c *Connection) Publish(ctx context.Context, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("queue: marshal payload: %w", err)
	}

	err = c.channel.PublishWithContext(ctx,
		"",        // exchange: default direct
		queueName, // routing key = queue name
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent, // survive broker restart
			Body:         body,
		},
	)
	if err != nil {
		return fmt.Errorf("queue: publish to %q: %w", queueName, err)
	}

	slog.Info("job published to rabbitmq", "queue", queueName, "body_len", len(body))
	return nil
}

// IsConnected returns true if the underlying AMQP connection is alive.
func (c *Connection) IsConnected() bool {
	return c.conn != nil && !c.conn.IsClosed()
}

// Close gracefully closes the channel and connection.
func (c *Connection) Close() {
	if c.channel != nil {
		_ = c.channel.Close()
	}
	if c.conn != nil {
		_ = c.conn.Close()
	}
	slog.Info("rabbitmq connection closed")
}

// QueueStats returns the number of ready and unacknowledged messages
// in job_queue by inspecting the channel's queue inspect result.
func (c *Connection) QueueStats() (ready, unacked int, err error) {
	q, err := c.channel.QueueInspect(queueName)
	if err != nil {
		return 0, 0, fmt.Errorf("queue: inspect %q: %w", queueName, err)
	}
	return q.Messages, q.Consumers, nil
}

// --------------------------------------------------------------------
// Consumer-side helpers (used by worker only)
// --------------------------------------------------------------------

// NewConsumerConnection dials RabbitMQ for a worker, sets QoS prefetch=1,
// and returns a ready-to-consume AMQP channel.
func NewConsumerConnection(url string) (*amqp.Connection, *amqp.Channel, error) {
	const maxRetries = 10
	var conn *amqp.Connection
	var err error

	for i := 1; i <= maxRetries; i++ {
		conn, err = amqp.Dial(url)
		if err == nil {
			break
		}
		wait := time.Duration(i) * 500 * time.Millisecond
		slog.Warn("worker: rabbitmq not ready, retrying",
			"attempt", i, "max", maxRetries, "wait", wait, "error", err)
		time.Sleep(wait)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("queue: worker connect failed after %d attempts: %w", maxRetries, err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, nil, fmt.Errorf("queue: worker open channel: %w", err)
	}

	// Ensure the queue exists on the worker side as well.
	if err := declareQueue(ch); err != nil {
		return nil, nil, err
	}

	// QoS prefetch=1 — fair dispatch across multiple worker containers.
	// Blueprint §12 & Rules §10: channel.Qos(1, 0, false) WAJIB.
	if err := ch.Qos(1, 0, false); err != nil {
		return nil, nil, fmt.Errorf("queue: set QoS: %w", err)
	}

	slog.Info("worker: rabbitmq consumer channel ready", "queue", queueName, "prefetch", 1)
	return conn, ch, nil
}
