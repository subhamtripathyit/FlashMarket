// Handles authenticated product creation and retrieval. The session identifies the owner.

package httpapi

import (
	"encoding/json"
	"errors"
	"flashmarket/backend/internal/auth"
	"flashmarket/backend/internal/products"
	"io"
	"net/http"
)

// productRoutes reuses the auth service. The request body has no owner field.
func productRoutes(mux *http.ServeMux, service AuthService, store *products.Store) {
	// Create: authenticate first, decode allowed fields, validate, then save.
	mux.HandleFunc("POST /products", func(w http.ResponseWriter, r *http.Request) {
		user, err := service.CurrentUser(r.Context(), sessionToken(r))
		if errors.Is(err, auth.ErrUnauthenticated) {
			respondError(w, 401, "Sign in required.")
			return
		}
		if err != nil {
			respondError(w, 500, "Unable to check account.")
			return
		}
		var input struct {
			Title       string `json:"title"`
			Description string `json:"description"`
		}
		// Reject extra fields such as owner_id and prevent oversized request bodies.
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32*1024))
		d.DisallowUnknownFields()
		if err := d.Decode(&input); err != nil {
			respondError(w, 400, "Invalid product body.")
			return
		}
		if err := d.Decode(&struct{}{}); err != io.EOF {
			respondError(w, 400, "Invalid product body.")
			return
		}
		// Use the session account ID, never an owner value supplied by the browser.
		p, err := store.Create(r.Context(), user.ID, input.Title, input.Description)
		if errors.Is(err, products.ErrInvalid) {
			respondError(w, 400, "Title must contain 1–120 characters; description must be at most 5,000 characters.")
			return
		}
		if err != nil {
			respondError(w, 500, "Unable to save product.")
			return
		}
		w.Header().Set("Location", "/products/"+p.ID)
		respondJSON(w, 201, p)
	})
	// Retrieve: the store requires both the product ID and the authenticated owner ID.
	mux.HandleFunc("GET /products/{id}", func(w http.ResponseWriter, r *http.Request) {
		user, err := service.CurrentUser(r.Context(), sessionToken(r))
		if errors.Is(err, auth.ErrUnauthenticated) {
			respondError(w, 401, "Sign in required.")
			return
		}
		if err != nil {
			respondError(w, 500, "Unable to check account.")
			return
		}
		p, err := store.Get(r.Context(), user.ID, r.PathValue("id"))
		if errors.Is(err, products.ErrNotFound) {
			respondError(w, 404, "Product not found.")
			return
		}
		if err != nil {
			respondError(w, 500, "Unable to load product.")
			return
		}
		respondJSON(w, 200, p)
	})
}
