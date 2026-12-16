package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeJobCreator struct {
	job *Job
	err error
}

func (f *fakeJobCreator) CreateJob(ctx context.Context, job *Job) error {
	if f.err != nil {
		return f.err
	}

	job.ID = "test-job-id"
	job.Status = StatusPending
	job.Attempts = 0

	f.job = job
	return nil
}

func TestCreateJob(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		storeError     error
		expectedStatus int
	}{
		{
			name: "valid job",
			body: `{
				"type": "email.send",
				"payload": {"to": "user@example.com"},
				"priority": 5
			}`,
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "invalid JSON",
			body:           `{"type":`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "missing job type",
			body: `{
				"payload": {"to": "user@example.com"}
			}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "missing payload",
			body: `{
				"type": "email.send"
			}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "invalid max attempts",
			body: `{
				"type": "email.send",
				"payload": {"to": "user@example.com"},
				"max_attempts": 101
			}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "unknown field",
			body: `{
				"type": "email.send",
				"payload": {"to": "user@example.com"},
				"unknown": true
			}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "database error",
			body: `{
				"type": "email.send",
				"payload": {"to": "user@example.com"}
			}`,
			storeError:     errors.New("database unavailable"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeJobCreator{err: tt.storeError}
			handler := NewHandler(store)

			req := httptest.NewRequest(
				http.MethodPost,
				"/jobs",
				strings.NewReader(tt.body),
			)

			rec := httptest.NewRecorder()

			handler.CreateJob(rec, req)

			if rec.Code != tt.expectedStatus {
				t.Fatalf(
					"expected status %d, got %d; body: %s",
					tt.expectedStatus,
					rec.Code,
					rec.Body.String(),
				)
			}

			if tt.expectedStatus == http.StatusCreated {
				if store.job == nil {
					t.Fatal("expected job to be saved")
				}

				if store.job.ID != "test-job-id" {
					t.Errorf("unexpected job ID: %s", store.job.ID)
				}

				if store.job.Type != "email.send" {
					t.Errorf("unexpected job type: %s", store.job.Type)
				}

				if store.job.MaxAttempts != 5 {
					t.Errorf("expected default max attempts 5, got %d",
						store.job.MaxAttempts)
				}

				var response Job
				if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if response.ID != "test-job-id" {
					t.Errorf("unexpected response ID: %s", response.ID)
				}
			}
		})
	}
}
