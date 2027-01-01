// Defines authenticated routes for creating, opening, and publishing auctions.

package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"flashmarket/backend/internal/auctions"
	"flashmarket/backend/internal/auth"
)

// AuctionStore is the small part of the database layer needed by these routes.
// Keeping this interface narrow makes authorization behavior testable.
type AuctionStore interface {
	CreateDraft(context.Context, string, string) (auctions.Auction, error)
	Publish(context.Context, string, string) (auctions.Auction, error)
	GetOwned(context.Context, string, string) (auctions.Auction, error)
	SetTerms(context.Context, string, string, auctions.Terms) (auctions.ScheduledDraft, error)
	GetTerms(context.Context, string, string) (*auctions.Terms, error)
}

// auctionRoutes exposes seller-only auction operations.
// Only drafts can be edited or published.
func auctionRoutes(mux *http.ServeMux, service AuthService, store AuctionStore) {
	auctionTermsRoutes(mux, service, store)
	mux.HandleFunc("POST /auctions", func(w http.ResponseWriter, r *http.Request) {
		// The session supplies the seller ID. A client cannot choose the seller.
		user, err := service.CurrentUser(r.Context(), sessionToken(r))
		if errors.Is(err, auth.ErrUnauthenticated) {
			respondError(w, http.StatusUnauthorized, "Sign in required.")
			return
		}
		if err != nil {
			respondError(w, http.StatusInternalServerError, "Unable to check account.")
			return
		}

		// Accept exactly one small JSON object. Unknown fields such as seller_id
		// are rejected so the request cannot imply powers this endpoint lacks.
		var input struct {
			ProductID string `json:"product_id"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32*1024))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			respondError(w, http.StatusBadRequest, "Invalid auction body.")
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			respondError(w, http.StatusBadRequest, "Invalid auction body.")
			return
		}
		if input.ProductID == "" {
			respondError(w, http.StatusBadRequest, "Product ID is required.")
			return
		}

		draft, err := store.CreateDraft(r.Context(), user.ID, input.ProductID)
		if errors.Is(err, auctions.ErrProductNotOwned) {
			// A missing product and someone else's product look identical to callers.
			respondError(w, http.StatusNotFound, "Product not found.")
			return
		}
		if err != nil {
			respondError(w, http.StatusInternalServerError, "Unable to create auction draft.")
			return
		}
		w.Header().Set("Location", "/auctions/"+draft.ID)
		respondJSON(w, http.StatusCreated, draft)
	})

	mux.HandleFunc("GET /auctions/{id}", func(w http.ResponseWriter, r *http.Request) {
		user, err := service.CurrentUser(r.Context(), sessionToken(r))
		if errors.Is(err, auth.ErrUnauthenticated) {
			respondError(w, http.StatusUnauthorized, "Sign in required.")
			return
		}
		if err != nil {
			respondError(w, http.StatusInternalServerError, "Unable to check account.")
			return
		}

		// The database query includes seller ID; knowing an auction ID alone does
		// not allow one account to see another account's unpublished draft.
		draft, err := store.GetOwned(r.Context(), user.ID, r.PathValue("id"))
		if errors.Is(err, auctions.ErrNotFound) {
			respondError(w, http.StatusNotFound, "Auction not found.")
			return
		}
		if err != nil {
			respondError(w, http.StatusInternalServerError, "Unable to load auction.")
			return
		}
		respondJSON(w, http.StatusOK, draft)
	})

	// Publish uses the saved terms and session identity. Only the ID is needed.
	mux.HandleFunc("POST /auctions/{id}/publish", func(w http.ResponseWriter, r *http.Request) {
		user, err := service.CurrentUser(r.Context(), sessionToken(r))
		if errors.Is(err, auth.ErrUnauthenticated) {
			respondError(w, http.StatusUnauthorized, "Sign in required.")
			return
		}
		if err != nil {
			respondError(w, http.StatusInternalServerError, "Unable to check account.")
			return
		}
		if _, err := io.ReadFull(r.Body, make([]byte, 1)); err != io.EOF {
			respondError(w, http.StatusBadRequest, "Publish requires an empty body.")
			return
		}
		// The store rechecks ownership and time under lock before committing.
		scheduled, err := store.Publish(r.Context(), user.ID, r.PathValue("id"))
		switch {
		case errors.Is(err, auctions.ErrNotFound):
			respondError(w, http.StatusNotFound, "Auction not found.")
		case errors.Is(err, auctions.ErrAlreadyPublished):
			respondError(w, http.StatusConflict, "Auction is already scheduled.")
		case errors.Is(err, auctions.ErrInvalidTerms):
			respondError(w, http.StatusConflict, "Save complete terms with a future start before publishing.")
		case err != nil:
			respondError(w, http.StatusInternalServerError, "Unable to publish auction.")
		default:
			respondJSON(w, http.StatusOK, scheduled)
		}
	})
}
