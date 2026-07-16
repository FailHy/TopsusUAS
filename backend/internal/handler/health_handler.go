package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"jobqueue/internal/repository"
	"jobqueue/internal/queue"
)

// HealthHandler handles GET /health.
type HealthHandler struct {
	repo   *repository.JobRepository
	mqConn *queue.Connection
}

// NewHealth constructs a HealthHandler.
func NewHealth(repo *repository.JobRepository, mqConn *queue.Connection) *HealthHandler {
	return &HealthHandler{repo: repo, mqConn: mqConn}
}

// Health handles GET /health.
// Returns 200 when both Redis and RabbitMQ are reachable, 503 otherwise.
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	redisStatus := "connected"
	rabbitStatus := "connected"
	httpStatus := http.StatusOK

	if err := h.repo.Ping(r.Context()); err != nil {
		slog.Warn("health: redis unreachable", "error", err)
		redisStatus = "disconnected"
		httpStatus = http.StatusServiceUnavailable
	}

	if !h.mqConn.IsConnected() {
		slog.Warn("health: rabbitmq connection closed")
		rabbitStatus = "disconnected"
		httpStatus = http.StatusServiceUnavailable
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":   statusText(httpStatus),
		"redis":    redisStatus,
		"rabbitmq": rabbitStatus,
	})
}

func statusText(code int) string {
	if code == http.StatusOK {
		return "ok"
	}
	return "degraded"
}
