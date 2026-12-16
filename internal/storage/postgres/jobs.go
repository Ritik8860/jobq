package postgres

import (
	"context"
	"fmt"

	"github.com/Ritik8860/jobq/internal/jobs"
)

func (p *Store) CreateJob(ctx context.Context, job *jobs.Job) error {
	query := `
        INSERT INTO jobs (
            job_type,
            payload,
            priority,
            max_attempts,
            idempotency_key
        )
        VALUES ($1, $2, $3, $4, $5)
        RETURNING
            id,
            status,
            attempts,
            scheduled_at,
            created_at,
            updated_at
    `

	err := p.pool.QueryRow(
		ctx,
		query,
		job.Type,
		job.Payload,
		job.Priority,
		job.MaxAttempts,
		job.IdempotencyKey,
	).Scan(
		&job.ID,
		&job.Status,
		&job.Attempts,
		&job.ScheduledAt,
		&job.CreatedAt,
		&job.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("create job: %w", err)
	}

	return nil
}
