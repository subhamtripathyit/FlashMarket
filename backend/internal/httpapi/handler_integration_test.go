// Tests the account and session lifecycle through HTTP against PostgreSQL.

package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"flashmarket/backend/internal/auth"
	"flashmarket/backend/internal/migrations"
)

// Run the HTTP handlers against PostgreSQL to verify that account and session changes are saved.
func TestAccountRoundTrip(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	if err := migrations.Run(ctx, databaseURL); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	handler := Handler(auth.New(pool), "http://localhost:5173", false)
	email := fmt.Sprintf("day1-%d@example.com", time.Now().UnixNano())
	password := "a long test password"
	// Build requests in memory and pass cookies between them as a browser would.
	send := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		if method == http.MethodPost {
			request.Header.Set("Origin", "http://localhost:5173")
			if body != "" {
				request.Header.Set("Content-Type", "application/json")
			}
		}
		if cookie != nil {
			request.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}
	credentials := fmt.Sprintf(`{"email":%q,"password":%q}`, email, password)
	created := send(http.MethodPost, "/auth/register", credentials, nil)
	if created.Code != http.StatusCreated {
		t.Fatalf("register: %d %s", created.Code, created.Body.String())
	}
	cookies := created.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected session cookie, got %d", len(cookies))
	}
	cookie := cookies[0]
	var userID string
	if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email=$1`, email).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
		pool.Close()
	}()
	// Check that the registration cookie identifies the account on a separate request.
	if got := send(http.MethodGet, "/me", "", cookie); got.Code != http.StatusOK || !strings.Contains(got.Body.String(), email) {
		t.Fatalf("me: %d %s", got.Code, got.Body.String())
	}
	// Duplicate accounts should return 409. A wrong password should return 401.
	if got := send(http.MethodPost, "/auth/register", credentials, nil); got.Code != http.StatusConflict {
		t.Fatalf("duplicate registration: %d", got.Code)
	}
	bad := fmt.Sprintf(`{"email":%q,"password":"incorrect password"}`, email)
	if got := send(http.MethodPost, "/auth/login", bad, nil); got.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password: %d", got.Code)
	}
	// Reuse the original cookie after logout to prove the server revoked the session.
	if got := send(http.MethodPost, "/auth/logout", "", cookie); got.Code != http.StatusNoContent {
		t.Fatalf("logout: %d", got.Code)
	}
	if got := send(http.MethodGet, "/me", "", cookie); got.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session: %d", got.Code)
	}
	loggedIn := send(http.MethodPost, "/auth/login", credentials, nil)
	if loggedIn.Code != http.StatusOK {
		t.Fatalf("login: %d %s", loggedIn.Code, loggedIn.Body.String())
	}
	// Move the new session into the past to test expiry without waiting seven days.
	loginCookie := loggedIn.Result().Cookies()[0]
	if _, err := pool.Exec(ctx, `UPDATE sessions SET created_at=now()-interval '8 days', expires_at=now()-interval '1 day' WHERE user_id=$1`, userID); err != nil {
		t.Fatal(err)
	}
	if got := send(http.MethodGet, "/me", "", loginCookie); got.Code != http.StatusUnauthorized {
		t.Fatalf("expired session: %d", got.Code)
	}
}
