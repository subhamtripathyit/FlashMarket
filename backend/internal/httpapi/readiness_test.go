// Verifies readiness responses, probe deadlines, and PostgreSQL wiring.
package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestReadiness(t *testing.T) {
	tests := []struct {
		name   string
		ping   func(context.Context) error
		status int
		body   string
	}{
		{"healthy", func(context.Context) error { return nil }, 200, "{\"status\":\"ready\"}\n"},
		{"failure", func(context.Context) error { return errors.New("private database details") }, 503, "{\"status\":\"not_ready\"}\n"},
		{"deadline", func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }, 503, "{\"status\":\"not_ready\"}\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			api := WithReadiness(Handler(&fakeAuth{}, "", false), func(ctx context.Context) error {
				calls++
				deadline, ok := ctx.Deadline()
				if !ok || time.Until(deadline) > 2*time.Second {
					t.Fatal("missing two-second probe deadline")
				}
				return tc.ping(ctx)
			})
			ready := httptest.NewRecorder()
			api.ServeHTTP(ready, httptest.NewRequest(http.MethodGet, "/ready", nil))
			if ready.Code != tc.status || ready.Body.String() != tc.body || ready.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("readiness response: %d %q", ready.Code, ready.Body.String())
			}
			health := httptest.NewRecorder()
			api.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/health", nil))
			if health.Code != 200 || health.Body.String() != "{\"status\":\"ok\"}\n" || calls != 1 {
				t.Fatalf("liveness response: %d %q with %d database calls", health.Code, health.Body.String(), calls)
			}
		})
	}
}

func TestReadinessPostgreSQL(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	api := WithReadiness(Handler(&fakeAuth{}, "", false), pool.Ping)
	response := httptest.NewRecorder()
	api.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/ready", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("expected PostgreSQL readiness, got %d", response.Code)
	}
}
