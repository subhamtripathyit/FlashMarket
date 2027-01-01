// Wires API routes and handles accounts, session cookies, browser origin checks, and shared JSON responses.

package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"flashmarket/backend/internal/auth"
	"flashmarket/backend/internal/products"
)

const cookieName = "flashmarket_session"

// AuthService is the account behavior the HTTP layer needs from PostgreSQL-backed auth.
type AuthService interface {
	Register(context.Context, string, string) (auth.User, string, error)
	Login(context.Context, string, string) (auth.User, string, error)
	CurrentUser(context.Context, string) (auth.User, error)
	Logout(context.Context, string) error
}

// Credentials is the JSON body accepted by registration and login.
type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Handler wires the account routes and applies the browser origin policy to writes.
func Handler(service AuthService, frontendOrigin string, secureCookie bool, stores ...*products.Store) http.Handler {
	return handler(service, frontendOrigin, secureCookie, nil, stores...)
}

// HandlerWithAuctions adds draft auction routes while keeping the existing
// account and product handler available to older callers and tests.
func HandlerWithAuctions(service AuthService, frontendOrigin string, secureCookie bool, auctionStore AuctionStore, stores ...*products.Store) http.Handler {
	return handler(service, frontendOrigin, secureCookie, auctionStore, stores...)
}

func handler(service AuthService, frontendOrigin string, secureCookie bool, auctionStore AuctionStore, stores ...*products.Store) http.Handler {
	mux := http.NewServeMux()
	if len(stores) > 0 {
		productRoutes(mux, service, stores[0])
	}
	if auctionStore != nil {
		auctionRoutes(mux, service, auctionStore)
	}
	// Report that the HTTP server is responding. This route does not query the database.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	// Read the form, create the account and its first session, then send the cookie with HTTP 201.
	mux.HandleFunc("POST /auth/register", func(w http.ResponseWriter, r *http.Request) {
		credentials, ok := readCredentials(w, r)
		if !ok {
			return
		}
		user, token, err := service.Register(r.Context(), credentials.Email, credentials.Password)
		switch {
		case errors.Is(err, auth.ErrInvalidInput):
			respondError(w, http.StatusBadRequest, "Enter a valid email and a password of at least 12 characters.")
		case errors.Is(err, auth.ErrEmailTaken):
			respondError(w, http.StatusConflict, "Email is already registered.")
		case err != nil:
			respondError(w, http.StatusInternalServerError, "Unable to create account.")
		default:
			setSessionCookie(w, token, secureCookie)
			respondJSON(w, http.StatusCreated, user)
		}
	})
	// Verify an existing account and return a fresh session cookie on success.
	mux.HandleFunc("POST /auth/login", func(w http.ResponseWriter, r *http.Request) {
		credentials, ok := readCredentials(w, r)
		if !ok {
			return
		}
		user, token, err := service.Login(r.Context(), credentials.Email, credentials.Password)
		switch {
		case errors.Is(err, auth.ErrInvalidCredentials):
			respondError(w, http.StatusUnauthorized, "Invalid email or password.")
		case err != nil:
			respondError(w, http.StatusInternalServerError, "Unable to sign in.")
		default:
			setSessionCookie(w, token, secureCookie)
			respondJSON(w, http.StatusOK, user)
		}
	})
	// Revoke the database session first. Then tell the browser to delete its cookie.
	mux.HandleFunc("POST /auth/logout", func(w http.ResponseWriter, r *http.Request) {
		if err := service.Logout(r.Context(), sessionToken(r)); err != nil {
			respondError(w, http.StatusInternalServerError, "Unable to sign out.")
			return
		}
		http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: secureCookie})
		w.WriteHeader(http.StatusNoContent)
	})
	// Let React restore the signed-in view after a refresh by checking the existing cookie.
	mux.HandleFunc("GET /me", func(w http.ResponseWriter, r *http.Request) {
		user, err := service.CurrentUser(r.Context(), sessionToken(r))
		switch {
		case errors.Is(err, auth.ErrUnauthenticated):
			respondError(w, http.StatusUnauthorized, "Sign in required.")
		case err != nil:
			respondError(w, http.StatusInternalServerError, "Unable to load account.")
		default:
			respondJSON(w, http.StatusOK, user)
		}
	})
	// Allow credentialed requests from the configured frontend and reject writes
	// from other origins before any route can change account or session state.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		w.Header().Add("Vary", "Origin")
		if origin == frontendOrigin {
			w.Header().Set("Access-Control-Allow-Origin", frontendOrigin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		// Answer the browser's preflight request before it sends a cross-origin JSON POST.
		if r.Method == http.MethodOptions {
			if origin != frontendOrigin {
				respondError(w, http.StatusForbidden, "Origin not allowed.")
				return
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		// Reject writes from any origin other than the configured frontend.
		if r.Method != http.MethodGet && r.Method != http.MethodHead && origin != frontendOrigin {
			respondError(w, http.StatusForbidden, "Origin not allowed.")
			return
		}
		mux.ServeHTTP(w, r)
	})
}

// readCredentials accepts one bounded JSON object and rejects unknown fields or trailing data.
func readCredentials(w http.ResponseWriter, r *http.Request) (Credentials, bool) {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		respondError(w, http.StatusUnsupportedMediaType, "Use application/json.")
		return Credentials{}, false
	}
	var value Credentials
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body.")
		return Credentials{}, false
	}
	// A second decode should hit the end of the body. Reject a request that sends another JSON value.
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		respondError(w, http.StatusBadRequest, "Invalid request body.")
		return Credentials{}, false
	}
	return value, true
}

// sessionToken reads the opaque session value from the browser cookie.
func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// setSessionCookie keeps the token out of JavaScript and restricts cross-site sending.
func setSessionCookie(w http.ResponseWriter, token string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/", HttpOnly: true,
		Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: int(auth.SessionLifetime.Seconds()),
	})
}

// respondJSON writes a consistent JSON status and body for the API.
func respondJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// respondError uses the same JSON shape for errors from the account routes.
func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
