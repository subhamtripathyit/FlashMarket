// Handles authenticated requests to read or replace auction terms.

package httpapi

import (
	"encoding/json"
	"errors"
	"flashmarket/backend/internal/auctions"
	"flashmarket/backend/internal/auth"
	"io"
	"net/http"
)

// auctionTermsRoutes keeps terms separate from draft creation. PUT replaces
// the complete set of terms; GET returns {"terms":null} before the first save.
func auctionTermsRoutes(mux *http.ServeMux, service AuthService, store AuctionStore) {
	handle := func(w http.ResponseWriter, r *http.Request) {
		user, err := service.CurrentUser(r.Context(), sessionToken(r))
		if errors.Is(err, auth.ErrUnauthenticated) {
			respondError(w, 401, "Sign in required.")
			return
		}
		if err != nil {
			respondError(w, 500, "Unable to check account.")
			return
		}
		if r.Method == http.MethodGet {
			terms, err := store.GetTerms(r.Context(), user.ID, r.PathValue("id"))
			if errors.Is(err, auctions.ErrNotFound) {
				respondError(w, 404, "Auction draft not found.")
				return
			}
			if err != nil {
				respondError(w, 500, "Unable to load terms.")
				return
			}
			respondJSON(w, 200, map[string]any{"terms": terms})
			return
		}
		// Strict JSON prevents silently ignoring a misspelled field or seller ID.
		// time.Time decoding requires an RFC3339 instant with a timezone offset.
		var terms auctions.Terms
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32*1024))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&terms); err != nil {
			respondError(w, 400, "Invalid terms body. Use timestamps with a timezone.")
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			respondError(w, 400, "Expected one terms object.")
			return
		}
		saved, err := store.SetTerms(r.Context(), user.ID, r.PathValue("id"), terms)
		if errors.Is(err, auctions.ErrInvalidTerms) {
			respondError(w, 400, "Use USD, a positive price in cents, a future start, and a duration of at least one hour.")
			return
		}
		if errors.Is(err, auctions.ErrNotFound) {
			respondError(w, 404, "Auction draft not found or start time has passed.")
			return
		}
		if err != nil {
			respondError(w, 500, "Unable to save terms.")
			return
		}
		respondJSON(w, 200, map[string]any{"terms": saved.Terms})
	}
	mux.HandleFunc("GET /auctions/{id}/terms", handle)
	mux.HandleFunc("PUT /auctions/{id}/terms", handle)
}
