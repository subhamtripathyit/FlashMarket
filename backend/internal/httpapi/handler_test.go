// Tests health, browser origin enforcement, and authentication responses with a fake account service.

package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"flashmarket/backend/internal/auth"
)

// Replace PostgreSQL with predictable responses so these tests focus on HTTP behavior.
type fakeAuth struct {
	registered bool
}

func (f *fakeAuth) Register(_ context.Context, email, password string) (auth.User, string, error) {
	f.registered = true
	if email == "taken@example.com" {
		return auth.User{}, "", auth.ErrEmailTaken
	}
	return auth.User{ID: "user-1", Email: email}, "token", nil
}
func (f *fakeAuth) Login(_ context.Context, email, password string) (auth.User, string, error) {
	return auth.User{}, "", auth.ErrInvalidCredentials
}
func (f *fakeAuth) CurrentUser(_ context.Context, token string) (auth.User, error) {
	if token != "token" {
		return auth.User{}, auth.ErrUnauthenticated
	}
	return auth.User{ID: "user-1", Email: "seller@example.com"}, nil
}
func (f *fakeAuth) Logout(_ context.Context, token string) error { return nil }

func TestHealth(t *testing.T) {
	response := httptest.NewRecorder()
	Handler(&fakeAuth{}, "http://localhost:5173", false).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))
	if response.Code != http.StatusOK || response.Body.String() != "{\"status\":\"ok\"}\n" {
		t.Fatalf("unexpected health response: %d %q", response.Code, response.Body.String())
	}
}

// Check that an unapproved browser origin cannot reach the registration service.
func TestRegisterRequiresAllowedOrigin(t *testing.T) {
	service := &fakeAuth{}
	request := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(`{"email":"seller@example.com","password":"a long password"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "https://other.example")
	response := httptest.NewRecorder()
	Handler(service, "http://localhost:5173", false).ServeHTTP(response, request)
	if response.Code != http.StatusForbidden || service.registered {
		t.Fatalf("origin check failed: %d", response.Code)
	}
}

// Check the status and cookie flags sent to the browser after registration.
func TestRegisterSetsSessionCookie(t *testing.T) {
	service := &fakeAuth{}
	request := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(`{"email":"seller@example.com","password":"a long password"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "http://localhost:5173")
	response := httptest.NewRecorder()
	Handler(service, "http://localhost:5173", true).ServeHTTP(response, request)
	if response.Code != http.StatusCreated || !service.registered {
		t.Fatalf("register failed: %d %s", response.Code, response.Body.String())
	}
	cookies := response.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value != "token" || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatalf("unexpected session cookie: %+v", cookies)
	}
}

func TestMeRequiresSession(t *testing.T) {
	response := httptest.NewRecorder()
	Handler(&fakeAuth{}, "http://localhost:5173", false).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/me", nil))
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("got %d", response.Code)
	}
}

func TestLoginDoesNotRevealAccountExistence(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{"email":"missing@example.com","password":"wrong password"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "http://localhost:5173")
	response := httptest.NewRecorder()
	Handler(&fakeAuth{}, "http://localhost:5173", false).ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized || !strings.Contains(response.Body.String(), "Invalid email or password") {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
	}
}
