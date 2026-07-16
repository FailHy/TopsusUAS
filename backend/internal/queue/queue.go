package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const queueName = "job_queue"

// Connection wraps an AMQP connection and channel for the producer side.
type Connection struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	mgmtURL string // RabbitMQ Management HTTP API base URL (e.g. http://guest:guest@rabbitmq:15672)
}

// managementQueueResponse is the subset of fields returned by
// GET /api/queues/%2F/<queue> that we care about for queue stats.
type managementQueueResponse struct {
	MessagesReady          int `json:"messages_ready"`
	MessagesUnacknowledged int `json:"messages_unacknowledged"`
}

// NewConnection dials RabbitMQ with exponential backoff retry.
// mgmtURL is the RabbitMQ Management HTTP API base URL used for accurate
// queue stats (e.g. "http://guest:guest@rabbitmq:15672"). Pass an empty
// string to fall back to AMQP QueueInspect (processing will be 0).
// This handles Docker startup race conditions (service_healthy wait).
func NewConnection(amqpURL, mgmtURL string) (*Connection, error) {
	const maxRetries = 10
	var conn *amqp.Connection
	var err error

	for i := 1; i <= maxRetries; i++ {
		conn, err = amqp.Dial(amqpURL)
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

	slog.Info("rabbitmq connected", "queue", queueName, "management_api", mgmtURL != "")
	return &Connection{conn: conn, channel: ch, mgmtURL: mgmtURL}, nil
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

// QueueStats returns (queued, processing) for job_queue.
//
// Strategy (per Blueprint §9 IPO and §13 GET /queue/stats):
//  - PRIMARY: RabbitMQ Management HTTP API → messages_ready (queued)
//    and messages_unacknowledged (processing — in-flight messages)
//  - FALLBACK: AMQP QueueInspect → messages (queued), 0 (processing)
//    Used when mgmtURL is empty or the Management API is unreachable.
//
// The AMQP QueueInspect fallback previously returned q.Consumers
// (number of connected consumers, not in-flight messages) which was
// semantically incorrect for the "processing" counter.
func (c *Connection) QueueStats() (queued, processing int, err error) {
	if c.mgmtURL != "" {
		q, p, mErr := c.queueStatsViaManagement()
		if mErr == nil {
			return q, p, nil
		}
		slog.Warn("queue: management API failed, falling back to QueueInspect",
			"error", mErr)
	}

	// Fallback: AMQP passive queue declare.
	// q.Messages = ready messages; processing returned as 0
	// because AMQP does not expose messages_unacknowledged.
	q, inspectErr := c.channel.QueueInspect(queueName)
	if inspectErr != nil {
		return 0, 0, fmt.Errorf("queue: inspect %q: %w", queueName, inspectErr)
	}
	return q.Messages, 0, nil
}

// queueStatsViaManagement calls the RabbitMQ Management HTTP API to obtain
// accurate messages_ready (queued) and messages_unacknowledged (processing).
func (c *Connection) queueStatsViaManagement() (queued, processing int, err error) {
	u, parseErr := url.Parse(c.mgmtURL)
	if parseErr != nil {
		return 0, 0, fmt.Errorf("queue: parse management URL: %w", parseErr)
	}

	// Build the queue API URL without embedded credentials.
	apiURL := fmt.Sprintf("%s://%s/api/queues/%%2F/%s", u.Scheme, u.Host, queueName)

	req, reqErr := http.NewRequestWithContext(context.Background(), http.MethodGet, apiURL, nil)
	if reqErr != nil {
		return 0, 0, fmt.Errorf("queue: build management request: %w", reqErr)
	}

	// Set Basic Auth from URL credentials.
	if u.User != nil {
		password, _ := u.User.Password()
		req.SetBasicAuth(u.User.Username(), password)
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, doErr := client.Do(req)
	if doErr != nil {
		return 0, 0, fmt.Errorf("queue: management API request: %w", doErr)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, 0, fmt.Errorf("queue: management API returned HTTP %d", resp.StatusCode)
	}

	var stats managementQueueResponse
	if decErr := json.NewDecoder(resp.Body).Decode(&stats); decErr != nil {
		return 0, 0, fmt.Errorf("queue: decode management response: %w", decErr)
	}

	return stats.MessagesReady, stats.MessagesUnacknowledged, nil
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
