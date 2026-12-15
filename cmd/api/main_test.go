
package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	healthHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d",
			http.StatusOK, rec.Code)
	}

	expected := "jobq API is healthy\n"

	if rec.Body.String() != expected {
		t.Errorf("expected body %q, got %q",
			expected, rec.Body.String())
	}
}