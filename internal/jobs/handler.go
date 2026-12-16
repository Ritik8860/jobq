package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

type JobCreator interface {
	CreateJob(ctx context.Context, job *Job) error
}

type createJobRequest struct {
	Type        string          `json:"type"`
	Payload     json.RawMessage `json:"payload"`
	Priority    int             `json:"priority"`
	MaxAttempts int             `json:"max_attempts"`
}

type Handler struct {
	store JobCreator
}

func NewHandler(store JobCreator) *Handler {
	return &Handler{store: store}
}

func (h *Handler) CreateJob(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req createJobRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "invalid JSON request", http.StatusBadRequest)
		return
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		http.Error(w, "request must contain only one JSON object", http.StatusBadRequest)
		return
	}

	req.Type = strings.TrimSpace(req.Type)

	if req.Type == "" {
		http.Error(w, "type is required", http.StatusBadRequest)
		return
	}

	if len(req.Payload) == 0 || !json.Valid(req.Payload) {
		http.Error(w, "payload must be valid JSON", http.StatusBadRequest)
		return
	}

	if req.MaxAttempts == 0 {
		req.MaxAttempts = 5
	}

	if req.MaxAttempts < 1 || req.MaxAttempts > 100 {
		http.Error(w, "max_attempts must be between 1 and 100", http.StatusBadRequest)
		return
	}

	job := &Job{
		Type:        req.Type,
		Payload:     req.Payload,
		Priority:    req.Priority,
		MaxAttempts: req.MaxAttempts,
	}

	if err := h.store.CreateJob(r.Context(), job); err != nil {
		http.Error(w, "failed to create job", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(job); err != nil {
		// The response status has already been sent.
		return
	}
}
