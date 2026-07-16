package redisclient

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

// New creates and returns a connected Redis client.
// It retries up to maxRetries times with exponential backoff to handle
// Docker startup race conditions (service_healthy wait).
func New(addr, password string, db int) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	const maxRetries = 10
	for i := 1; i <= maxRetries; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := rdb.Ping(ctx).Err()
		cancel()

		if err == nil {
			slog.Info("redis connected", "addr", addr, "db", db)
			return rdb, nil
		}

		wait := time.Duration(i) * 500 * time.Millisecond
		slog.Warn("redis not ready, retrying",
			"attempt", i, "max", maxRetries, "wait", wait, "error", err)
		time.Sleep(wait)
	}

	return nil, fmt.Errorf("redis: failed to connect after %d attempts", maxRetries)
}
