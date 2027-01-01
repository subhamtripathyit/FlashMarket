// Adds a PostgreSQL readiness probe to the API handler.
package httpapi

import (
	"context"
	"log"
	"net/http"
	"time"
)

// WithReadiness adds a fresh dependency check on every probe. All other
// requests still go through the existing API handler.
func WithReadiness(api http.Handler, ping func(context.Context) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ready" || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
			api.ServeHTTP(w, r)
			return
		}
		// Include connection pool acquisition in the probe deadline.
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		w.Header().Set("Cache-Control", "no-store")
		if err := ping(ctx); err != nil || ctx.Err() != nil {
			log.Print("PostgreSQL readiness check failed")
			respondJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready"})
			return
		}
		respondJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
}
