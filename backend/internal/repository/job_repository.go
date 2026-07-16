package repository

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"jobqueue/internal/model"
)

const (
	// keyPrefix is the Redis Hash key prefix per Blueprint §11.
	keyPrefix = "job:"
	// indexKey is the Redis Sorted Set key per Blueprint §11.
	indexKey = "jobs:index"
	// statsDoneKey is the atomic counter key for done jobs.
	statsDoneKey = "queue:stats:done"
	// statsFailedKey is the atomic counter key for failed jobs.
	statsFailedKey = "queue:stats:failed"
)

// JobRepository handles all Redis operations for the Job domain.
type JobRepository struct {
	rdb *redis.Client
}

// New constructs a new JobRepository.
func New(rdb *redis.Client) *JobRepository {
	return &JobRepository{rdb: rdb}
}

// hashKey returns the Redis Hash key for a given job ID.
func hashKey(id string) string {
	return keyPrefix + id
}

// Save stores a Job into a Redis Hash and registers it in the Sorted Set index.
// This implements Blueprint §11 "Option B – Redis Hash".
func (r *JobRepository) Save(ctx context.Context, job *model.Job) error {
	key := hashKey(job.ID)

	// HSET job:{id} id type payload status progress created_at updated_at
	if err := r.rdb.HSet(ctx, key, map[string]interface{}{
		"id":         job.ID,
		"type":       job.Type,
		"payload":    job.Payload,
		"status":     job.Status,
		"progress":   job.Progress,
		"created_at": job.CreatedAt,
		"updated_at": job.UpdatedAt,
	}).Err(); err != nil {
		return fmt.Errorf("repository: HSET %s: %w", key, err)
	}

	// ZADD jobs:index <unix_timestamp> <job_id>
	ts, err := time.Parse(time.RFC3339Nano, job.CreatedAt)
	if err != nil {
		ts = time.Now()
	}
	score := float64(ts.UnixNano())
	if err := r.rdb.ZAdd(ctx, indexKey, redis.Z{
		Score:  score,
		Member: job.ID,
	}).Err(); err != nil {
		return fmt.Errorf("repository: ZADD %s: %w", indexKey, err)
	}

	slog.Info("job saved to redis", "job_id", job.ID, "status", job.Status)
	return nil
}

// GetByID retrieves a Job from its Redis Hash via HGETALL.
// Returns (nil, nil) when the key does not exist.
func (r *JobRepository) GetByID(ctx context.Context, id string) (*model.Job, error) {
	key := hashKey(id)
	fields, err := r.rdb.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("repository: HGETALL %s: %w", key, err)
	}
	if len(fields) == 0 {
		return nil, nil // not found
	}

	progress, _ := strconv.Atoi(fields["progress"])
	return &model.Job{
		ID:        fields["id"],
		Type:      fields["type"],
		Payload:   fields["payload"],
		Status:    fields["status"],
		Progress:  progress,
		CreatedAt: fields["created_at"],
		UpdatedAt: fields["updated_at"],
	}, nil
}

// List returns all jobs ordered newest-first from ZREVRANGE jobs:index.
func (r *JobRepository) List(ctx context.Context) ([]*model.Job, error) {
	// ZREVRANGE returns members from highest score (newest) to lowest (oldest).
	ids, err := r.rdb.ZRevRange(ctx, indexKey, 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("repository: ZREVRANGE %s: %w", indexKey, err)
	}

	jobs := make([]*model.Job, 0, len(ids))
	for _, id := range ids {
		job, err := r.GetByID(ctx, id)
		if err != nil {
			slog.Warn("failed to get job by id during list", "job_id", id, "error", err)
			continue
		}
		if job != nil {
			jobs = append(jobs, job)
		}
	}
	return jobs, nil
}

// UpdateStatus updates status, progress, and updated_at of a job in its Redis Hash.
func (r *JobRepository) UpdateStatus(ctx context.Context, id, status string, progress int) error {
	key := hashKey(id)
	now := time.Now().UTC().Format(time.RFC3339Nano)

	if err := r.rdb.HSet(ctx, key, map[string]interface{}{
		"status":     status,
		"progress":   progress,
		"updated_at": now,
	}).Err(); err != nil {
		return fmt.Errorf("repository: HSET update %s: %w", key, err)
	}

	slog.Info("job status updated", "job_id", id, "status", status, "progress", progress)
	return nil
}

// IncrDone atomically increments the done counter.
func (r *JobRepository) IncrDone(ctx context.Context) error {
	if err := r.rdb.Incr(ctx, statsDoneKey).Err(); err != nil {
		return fmt.Errorf("repository: INCR %s: %w", statsDoneKey, err)
	}
	return nil
}

// IncrFailed atomically increments the failed counter.
func (r *JobRepository) IncrFailed(ctx context.Context) error {
	if err := r.rdb.Incr(ctx, statsFailedKey).Err(); err != nil {
		return fmt.Errorf("repository: INCR %s: %w", statsFailedKey, err)
	}
	return nil
}

// GetStats reads done and failed counters from Redis.
func (r *JobRepository) GetStats(ctx context.Context) (done int64, failed int64, err error) {
	pipe := r.rdb.Pipeline()
	doneCmd := pipe.Get(ctx, statsDoneKey)
	failedCmd := pipe.Get(ctx, statsFailedKey)
	_, _ = pipe.Exec(ctx)

	done = parseCounter(doneCmd)
	failed = parseCounter(failedCmd)
	return done, failed, nil
}

// Ping checks the Redis connection health.
func (r *JobRepository) Ping(ctx context.Context) error {
	return r.rdb.Ping(ctx).Err()
}

func parseCounter(cmd *redis.StringCmd) int64 {
	v, err := cmd.Int64()
	if err != nil {
		return 0
	}
	return v
}
