package model

// Status constants for a Job lifecycle.
const (
	StatusQueued     = "queued"
	StatusProcessing = "processing"
	StatusDone       = "done"
	StatusFailed     = "failed"
)

// Job represents a single unit of work stored in Redis Hash (job:{id}).
// All fields are persisted as string values inside the Hash.
type Job struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Payload   string `json:"payload"`
	Status    string `json:"status"`
	Progress  int    `json:"progress"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// SubmitRequest is the JSON body expected by POST /jobs.
type SubmitRequest struct {
	Type    string `json:"type"`
	Payload string `json:"payload"`
}

// SubmitResponse is the JSON body returned on successful POST /jobs (HTTP 201).
type SubmitResponse struct {
	JobID    string `json:"job_id"`
	Status   string `json:"status"`
	Progress int    `json:"progress"`
}

// ErrorResponse is a generic JSON error body.
type ErrorResponse struct {
	Error string `json:"error"`
}
