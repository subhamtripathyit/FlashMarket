// Tests auction HTTP requests with real sessions and PostgreSQL, including ownership and locked terms.

package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"flashmarket/backend/internal/auctions"
	"flashmarket/backend/internal/auth"
	"flashmarket/backend/internal/migrations"
	"flashmarket/backend/internal/products"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TestAuctionDraftHTTP uses real sessions and PostgreSQL to verify that HTTP
// callers cannot create or read another seller's unpublished draft.
func TestAuctionDraftHTTP(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	if err := migrations.Run(ctx, url); err != nil {
		t.Fatal(err)
	}
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	service := auth.New(db)
	register := func(label string) (auth.User, string) {
		t.Helper()
		user, token, err := service.Register(ctx, fmt.Sprintf("%s-%d@example.com", label, time.Now().UnixNano()), "a long test password")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = db.Exec(context.Background(), "DELETE FROM users WHERE id=$1", user.ID) })
		return user, token
	}
	seller, sellerToken := register("auction-seller")
	_, otherToken := register("auction-other")
	product, err := (&products.Store{DB: db}).Create(ctx, seller.ID, "Camera", "Used")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), "DELETE FROM auctions WHERE product_id=$1", product.ID)
		_, _ = db.Exec(context.Background(), "DELETE FROM products WHERE id=$1", product.ID)
	})
	handler := HandlerWithAuctions(service, "http://localhost:5173", false, &auctions.Store{DB: db}, &products.Store{DB: db})
	send := func(method, path, body, token string, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Origin", "http://localhost:5173")
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.AddCookie(&http.Cookie{Name: cookieName, Value: token})
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, want, w.Body.String())
		}
		return w
	}
	body := fmt.Sprintf(`{"product_id":%q}`, product.ID)
	send("POST", "/auctions", body, "", 401)
	send("POST", "/auctions", body, otherToken, 404)
	send("POST", "/auctions", `{}`, sellerToken, 400)
	send("POST", "/auctions", `{"product_id":"bogus","seller_id":"spoofed"}`, sellerToken, 400)
	send("POST", "/auctions", `{"product_id":"bogus"} {}`, sellerToken, 400)
	created := send("POST", "/auctions", body, sellerToken, 201)
	var draft auctions.Auction
	if err := json.Unmarshal(created.Body.Bytes(), &draft); err != nil {
		t.Fatal(err)
	}
	if draft.ID == "" || draft.ProductID != product.ID || draft.SellerID != seller.ID || draft.Status != "draft" {
		t.Fatalf("wrong draft: %+v", draft)
	}
	path := "/auctions/" + draft.ID
	if created.Header().Get("Location") != path {
		t.Fatal("missing Location header")
	}
	loaded := send("GET", path, "", sellerToken, 200)
	var saved auctions.Auction
	if err := json.Unmarshal(loaded.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if saved != draft {
		t.Fatalf("retrieved draft differs: %+v", saved)
	}
	send("GET", path, "", otherToken, 404)
	send("GET", path, "", "", 401)
	send("GET", "/auctions/not-an-id", "", sellerToken, 404)

	// Terms start unset, then round-trip through a separate database-backed GET.
	publishPath := path + "/publish"
	send("POST", publishPath, "", sellerToken, 409)
	termsPath := path + "/terms"
	unset := send("GET", termsPath, "", sellerToken, 200)
	if !strings.Contains(unset.Body.String(), `"terms":null`) {
		t.Fatal("expected unset terms")
	}
	start := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
	termsBody := fmt.Sprintf(`{"currency":"USD","start_price_minor":1250,"starts_at":%q,"ends_at":%q}`, start.Format(time.RFC3339), start.Add(time.Hour).Format(time.RFC3339))
	send("PUT", termsPath, termsBody, "", 401)
	send("PUT", termsPath, termsBody, otherToken, 404)
	send("PUT", termsPath, strings.Replace(termsBody, "1250", "0", 1), sellerToken, 400)
	send("PUT", termsPath, strings.Replace(termsBody, "USD", "EUR", 1), sellerToken, 400)
	send("PUT", termsPath, strings.Replace(termsBody, start.Add(time.Hour).Format(time.RFC3339), start.Format(time.RFC3339), 1), sellerToken, 400)
	send("PUT", termsPath, termsBody+" {}", sellerToken, 400)
	written := send("PUT", termsPath, termsBody, sellerToken, 200)
	read := send("GET", termsPath, "", sellerToken, 200)
	if written.Body.String() != read.Body.String() {
		t.Fatal("terms differ after retrieval")
	}
	send("GET", termsPath, "", otherToken, 404)
	send("GET", termsPath, "", "", 401)

	// Reload both resources after publication to check status and locked terms.
	send("POST", publishPath, "", "", 401)
	send("POST", publishPath, "", otherToken, 404)
	send("POST", publishPath, "{}", sellerToken, 400)
	published := send("POST", publishPath, "", sellerToken, 200)
	draft.Status = "scheduled"
	for _, response := range []*httptest.ResponseRecorder{published, send("GET", path, "", sellerToken, 200)} {
		var got auctions.Auction
		if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil || got != draft {
			t.Fatalf("expected scheduled auction: %s", response.Body.String())
		}
	}
	send("POST", publishPath, "", sellerToken, 409)
	send("GET", path, "", otherToken, 404)
	send("GET", termsPath, "", otherToken, 404)
	send("PUT", termsPath, strings.Replace(termsBody, "1250", "2500", 1), sellerToken, 404)
	if send("GET", termsPath, "", sellerToken, 200).Body.String() != read.Body.String() {
		t.Fatal("scheduled terms changed")
	}
}
