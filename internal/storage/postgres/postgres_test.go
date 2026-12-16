package postgres

import (
	"context"
	"testing"
	"time"

	"encoding/json"
	"github.com/Ritik8860/jobq/internal/jobs"
	"github.com/joho/godotenv"
)

func TestNewPool(t *testing.T) {
	if err := godotenv.Load("../../../.env"); err != nil {
		t.Fatalf("failed to load environment: %v", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	pool, err := NewPool(ctx)
	if err != nil {
		t.Fatalf("failed to create postgres pool: %v", err)
	}
	defer pool.Close()

	if pool.Stat().TotalConns() == 0 {
		t.Fatal("expected at least one database connection")
	}
}

func TestCreateJob(t *testing.T) {
	if err := godotenv.Load("../../../.env"); err != nil {
		t.Fatalf("failed to load environment: %v", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	pool, err := NewPool(ctx)
	if err != nil {
		t.Fatalf("failed to create postgres pool: %v", err)
	}
	defer pool.Close()

	store := NewStore(pool)

	job := &jobs.Job{
		Type:        "email.send",
		Payload:     json.RawMessage(`{"to":"test@example.com"}`),
		Priority:    5,
		MaxAttempts: 3,
	}

	if err := store.CreateJob(ctx, job); err != nil {
		t.Fatalf("failed to create job: %v", err)
	}

	if job.ID == "" {
		t.Fatal("expected job ID to be generated")
	}

	if job.Status != jobs.StatusPending {
		t.Fatalf("expected pending status, got %s", job.Status)
	}

	if job.CreatedAt.IsZero() {
		t.Fatal("expected created_at timestamp")
	}

	t.Logf("created job successfully: %s", job.ID)
}
