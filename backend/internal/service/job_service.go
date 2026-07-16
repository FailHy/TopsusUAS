package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"jobqueue/internal/model"
	"jobqueue/internal/queue"
	"jobqueue/internal/repository"
)

// JobService contains all business logic for the job lifecycle.
// Handler → Service → Repository (+ Queue). Business logic stays here, NOT in handler.
type JobService struct {
	repo    *repository.JobRepository
	mqConn  *queue.Connection
}

// New constructs a JobService with its dependencies.
func New(repo *repository.JobRepository, mqConn *queue.Connection) *JobService {
	return &JobService{repo: repo, mqConn: mqConn}
}

// Submit validates input, creates a new job, persists it to Redis Hash,
// registers it in the Sorted Set index, and publishes the message to RabbitMQ.
// Returns the created job or an error.
func (s *JobService) Submit(ctx context.Context, req *model.SubmitRequest) (*model.Job, error) {
	// Validation per Blueprint §2 FR-02 and Rules §15.
	if req.Type == "" {
		return nil, fmt.Errorf("type is required")
	}
	if req.Payload == "" {
		return nil, fmt.Errorf("payload is required")
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	job := &model.Job{
		ID:        uuid.New().String(),
		Type:      req.Type,
		Payload:   req.Payload,
		Status:    model.StatusQueued,
		Progress:  0,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Persist to Redis Hash + ZSet index.
	if err := s.repo.Save(ctx, job); err != nil {
		return nil, fmt.Errorf("service: save job: %w", err)
	}

	// Publish to RabbitMQ job_queue.
	if err := s.mqConn.Publish(ctx, job); err != nil {
		return nil, fmt.Errorf("service: publish job: %w", err)
	}

	slog.Info("job submitted", "job_id", job.ID, "type", job.Type)
	return job, nil
}

// GetByID retrieves a single job by ID from Redis Hash.
// Returns (nil, nil) when the job does not exist.
func (s *JobService) GetByID(ctx context.Context, id string) (*model.Job, error) {
	return s.repo.GetByID(ctx, id)
}

// List returns all jobs ordered newest-first.
func (s *JobService) List(ctx context.Context) ([]*model.Job, error) {
	return s.repo.List(ctx)
}

// QueueStats returns the hybrid statistics:
//   - queued & processing from RabbitMQ queue inspection
//   - done & failed from Redis atomic counters
func (s *JobService) QueueStats(ctx context.Context) (queued, processing, done, failed int, err error) {
	// RabbitMQ side.
	ready, consumers, mqErr := s.mqConn.QueueStats()
	if mqErr != nil {
		slog.Warn("failed to get rabbitmq stats", "error", mqErr)
		// Non-fatal: return zeros for MQ stats.
	}
	queued = ready
	processing = consumers

	// Redis counter side.
	doneCount, failedCount, redisErr := s.repo.GetStats(ctx)
	if redisErr != nil {
		slog.Warn("failed to get redis stats", "error", redisErr)
	}
	done = int(doneCount)
	failed = int(failedCount)

	return queued, processing, done, failed, nil
}
