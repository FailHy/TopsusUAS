package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/joho/godotenv"

	"jobqueue/internal/config"
	"jobqueue/internal/model"
	"jobqueue/internal/queue"
	"jobqueue/internal/redisclient"
	"jobqueue/internal/repository"
)

func main() {
	// Load .env when present (ignored in Docker).
	_ = godotenv.Load()

	cfg := config.Load()
	setupLogger(cfg.LogLevel)

	slog.Info("worker starting", "env", cfg.AppEnv)

	// --- Infrastructure ---
	rdb, err := redisclient.New(cfg.RedisURL, cfg.RedisPass, cfg.RedisDB)
	if err != nil {
		slog.Error("worker: redis init failed", "error", err)
		os.Exit(1)
	}

	repo := repository.New(rdb)

	conn, ch, err := queue.NewConsumerConnection(cfg.RabbitMQURL)
	if err != nil {
		slog.Error("worker: rabbitmq init failed", "error", err)
		os.Exit(1)
	}
	defer conn.Close()
	defer ch.Close()

	// Start consuming — auto-ack=false for manual acknowledgement.
	msgs, err := ch.Consume(
		"job_queue", // queue
		"",          // consumer tag (auto-generated)
		false,       // auto-ack — MUST be false for manual ACK
		false,       // exclusive
		false,       // no-local
		false,       // no-wait
		nil,         // args
	)
	if err != nil {
		slog.Error("worker: consume failed", "error", err)
		os.Exit(1)
	}

	slog.Info("worker: ready, waiting for jobs")

	// Graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	for {
		select {
		case msg, ok := <-msgs:
			if !ok {
				slog.Warn("worker: delivery channel closed")
				return
			}
			processJob(msg, repo)

		case <-quit:
			slog.Info("worker: shutdown signal received, stopping")
			return
		}
	}
}

// processJob handles a single job delivery from RabbitMQ.
// It implements the full anti-Poison Pill protocol per Blueprint §12 & Rules §10:
//   - On success:         HSET done + INCR stats:done  + Manual ACK
//   - On permanent error: HSET failed + INCR stats:failed + Manual ACK (NOT NACK requeue=true)
func processJob(msg amqp.Delivery, repo *repository.JobRepository) {
	slog.Info("worker: job received", "body_len", len(msg.Body))

	// --- Parse ---
	var job model.Job
	if err := json.Unmarshal(msg.Body, &job); err != nil {
		slog.Error("worker: permanent error — invalid JSON payload",
			"error", err, "body", string(msg.Body))
		// Permanent error: ACK to remove from queue, no requeue.
		markFailed(repo, "", msg)
		return
	}

	ctx := context.Background()

	// --- Processing step 1: status=processing, progress=10 ---
	if err := repo.UpdateStatus(ctx, job.ID, model.StatusProcessing, 10); err != nil {
		slog.Warn("worker: transient error updating to processing",
			"job_id", job.ID, "error", err)
		// Treat as permanent to avoid poison pill — update to failed.
		markFailed(repo, job.ID, msg)
		return
	}
	slog.Info("worker: processing job", "job_id", job.ID, "type", job.Type)

	// Simulate first half of work.
	time.Sleep(2 * time.Second)

	// --- Processing step 2: progress=50 ---
	if err := repo.UpdateStatus(ctx, job.ID, model.StatusProcessing, 50); err != nil {
		slog.Warn("worker: error updating progress to 50",
			"job_id", job.ID, "error", err)
		markFailed(repo, job.ID, msg)
		return
	}

	// Simulate second half of work.
	time.Sleep(2 * time.Second)

	// --- Determine outcome: simulate permanent failure for specific payload ---
	if job.Payload == "fail" {
		slog.Warn("worker: permanent error — payload instructs failure",
			"job_id", job.ID)
		markFailed(repo, job.ID, msg)
		return
	}

	// --- Success: progress=100, status=done ---
	if err := repo.UpdateStatus(ctx, job.ID, model.StatusDone, 100); err != nil {
		slog.Error("worker: error finalising job as done",
			"job_id", job.ID, "error", err)
		markFailed(repo, job.ID, msg)
		return
	}

	// Atomically increment done counter.
	if err := repo.IncrDone(ctx); err != nil {
		slog.Warn("worker: failed to incr stats:done", "job_id", job.ID, "error", err)
		// Non-fatal for job outcome — proceed to ACK.
	}

	// Manual ACK — remove message from RabbitMQ.
	if err := msg.Ack(false); err != nil {
		slog.Error("worker: ack failed", "job_id", job.ID, "error", err)
	}

	slog.Info("worker: job done", "job_id", job.ID)
}

// markFailed handles any permanent/fatal error:
//  1. Update Redis Hash to status=failed, progress=0 (only when jobID is known)
//  2. INCR queue:stats:failed — ALWAYS, regardless of whether jobID is available.
//     This ensures JSON-corrupt messages that cannot be parsed (jobID="")
//     are still counted in the failed statistics (MAJOR-02 fix).
//  3. Manual ACK (NOT NACK requeue=true) — anti-Poison Pill rule.
func markFailed(repo *repository.JobRepository, jobID string, msg amqp.Delivery) {
	ctx := context.Background()

	// Update Redis Hash only when jobID is known (i.e. JSON was parsed successfully).
	if jobID != "" {
		if err := repo.UpdateStatus(ctx, jobID, model.StatusFailed, 0); err != nil {
			slog.Error("worker: failed to mark job as failed in redis",
				"job_id", jobID, "error", err)
		}
	}

	// ALWAYS increment failed counter — even for JSON parse errors where jobID="".
	// Previously this was inside `if jobID != ""`, causing silent undercount (MAJOR-02).
	if err := repo.IncrFailed(ctx); err != nil {
		slog.Warn("worker: failed to incr stats:failed", "job_id", jobID, "error", err)
	}

	// MUST use ACK (not NACK requeue=true) to prevent Poison Pill loop.
	// Blueprint §12, Rules §10: DILARANG KERAS NACK requeue=true untuk permanent error.
	if err := msg.Ack(false); err != nil {
		slog.Error("worker: ack failed after marking job failed",
			"job_id", jobID, "error", err)
	}

	slog.Info("worker: job marked as failed and ACKed", "job_id", jobID)
}

func setupLogger(level string) {
	var l slog.Level
	switch level {
	case "debug":
		l = slog.LevelDebug
	case "warn":
		l = slog.LevelWarn
	case "error":
		l = slog.LevelError
	default:
		l = slog.LevelInfo
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l})))
}
