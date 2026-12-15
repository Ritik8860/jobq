package postgres

import (
	"context"
	"testing"
	"time"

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
