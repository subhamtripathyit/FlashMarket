package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"flashmarket/backend/internal/auth"
)

const cookieName = "flashmarket_session"

type AuthService interface {
	Register(context.Context, string, string) (auth.User, string, error)
	Login(context.Context, string, string) (auth.User, string, error)
	CurrentUser(context.Context, string) (auth.User, error)
	Logout(context.Context, string) error
}

type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Handler(service AuthService, frontendOrigin string, secureCookie bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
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
	mux.HandleFunc("POST /auth/logout", func(w http.ResponseWriter, r *http.Request) {
		if err := service.Logout(r.Context(), sessionToken(r)); err != nil {
			respondError(w, http.StatusInternalServerError, "Unable to sign out.")
			return
		}
		http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: secureCookie})
		w.WriteHeader(http.StatusNoContent)
	})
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
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		w.Header().Add("Vary", "Origin")
		if origin == frontendOrigin {
			w.Header().Set("Access-Control-Allow-Origin", frontendOrigin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		if r.Method == http.MethodOptions {
			if origin != frontendOrigin {
				respondError(w, http.StatusForbidden, "Origin not allowed.")
				return
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && origin != frontendOrigin {
			respondError(w, http.StatusForbidden, "Origin not allowed.")
			return
		}
		mux.ServeHTTP(w, r)
	})
}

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
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		respondError(w, http.StatusBadRequest, "Invalid request body.")
		return Credentials{}, false
	}
	return value, true
}

func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func setSessionCookie(w http.ResponseWriter, token string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/", HttpOnly: true,
		Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: int(auth.SessionLifetime.Seconds()),
	})
}

func respondJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
