package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"jobqueue/internal/model"
	"jobqueue/internal/service"
)

// JobHandler handles HTTP requests for job-related endpoints.
// It ONLY: parses requests, calls service, returns JSON. No business logic here.
type JobHandler struct {
	svc *service.JobService
}

// New constructs a JobHandler.
func New(svc *service.JobService) *JobHandler {
	return &JobHandler{svc: svc}
}

// SubmitJob handles POST /jobs
// HTTP 201 on success, 400 on validation failure, 500 on server error.
func (h *JobHandler) SubmitJob(w http.ResponseWriter, r *http.Request) {
	var req model.SubmitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Warn("submit: invalid JSON body", "error", err)
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "invalid JSON body"})
		return
	}

	job, err := h.svc.Submit(r.Context(), &req)
	if err != nil {
		slog.Error("submit: service error", "error", err)
		// Distinguish validation errors (400) from server errors (500).
		status := http.StatusInternalServerError
		if isValidationError(err) {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, model.ErrorResponse{Error: err.Error()})
		return
	}

	slog.Info("POST /jobs", "job_id", job.ID, "type", job.Type)
	writeJSON(w, http.StatusCreated, model.SubmitResponse{
		JobID:    job.ID,
		Status:   job.Status,
		Progress: job.Progress,
	})
}

// GetJob handles GET /jobs/{id}
// HTTP 200 with job detail, 404 when not found.
func (h *JobHandler) GetJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "missing job id"})
		return
	}

	job, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		slog.Error("GET /jobs/{id}: service error", "id", id, "error", err)
		writeJSON(w, http.StatusInternalServerError, model.ErrorResponse{Error: "internal server error"})
		return
	}
	if job == nil {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: "job not found"})
		return
	}

	slog.Info("GET /jobs/{id}", "job_id", id, "status", job.Status)
	writeJSON(w, http.StatusOK, job)
}

// ListJobs handles GET /jobs
// HTTP 200 with array of jobs ordered newest-first.
func (h *JobHandler) ListJobs(w http.ResponseWriter, r *http.Request) {
	jobs, err := h.svc.List(r.Context())
	if err != nil {
		slog.Error("GET /jobs: service error", "error", err)
		writeJSON(w, http.StatusInternalServerError, model.ErrorResponse{Error: "internal server error"})
		return
	}

	// Return empty array instead of null for cleaner JSON.
	if jobs == nil {
		jobs = []*model.Job{}
	}

	slog.Info("GET /jobs", "count", len(jobs))
	writeJSON(w, http.StatusOK, jobs)
}

// QueueStats handles GET /queue/stats
// Returns hybrid stats: queued+processing from RabbitMQ, done+failed from Redis counter.
func (h *JobHandler) QueueStats(w http.ResponseWriter, r *http.Request) {
	queued, processing, done, failed, err := h.svc.QueueStats(r.Context())
	if err != nil {
		slog.Error("GET /queue/stats: service error", "error", err)
		writeJSON(w, http.StatusInternalServerError, model.ErrorResponse{Error: "internal server error"})
		return
	}

	slog.Info("GET /queue/stats", "queued", queued, "processing", processing, "done", done, "failed", failed)
	writeJSON(w, http.StatusOK, map[string]int{
		"queued":     queued,
		"processing": processing,
		"done":       done,
		"failed":     failed,
	})
}

// writeJSON serialises v to JSON and writes it to w with the given status code.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("failed to encode JSON response", "error", err)
	}
}

// isValidationError returns true when the error message indicates an input
// validation failure (type or payload missing). This keeps 400 vs 500 distinct
// without importing a custom error type.
func isValidationError(err error) bool {
	msg := err.Error()
	return msg == "type is required" || msg == "payload is required"
}
