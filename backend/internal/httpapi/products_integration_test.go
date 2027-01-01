// Tests product creation, validation, and owner-only retrieval through HTTP and PostgreSQL.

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

	"flashmarket/backend/internal/auth"
	"flashmarket/backend/internal/migrations"
	"flashmarket/backend/internal/products"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TestProductOwnership exercises the real session, HTTP, and database layers together.
// Two accounts prove that possession of a product ID does not grant access.
func TestProductOwnership(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	if err := migrations.Run(ctx, url); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	service := auth.New(pool)
	register := func(label string) (auth.User, string) {
		t.Helper()
		user, token, err := service.Register(ctx, fmt.Sprintf("%s-%d@example.com", label, time.Now().UnixNano()), "a long test password")
		if err != nil {
			t.Fatal(err)
		}
		return user, token
	}
	owner, ownerToken := register("owner")
	defer pool.Exec(ctx, "DELETE FROM users WHERE id=$1", owner.ID)
	other, otherToken := register("other")
	defer pool.Exec(ctx, "DELETE FROM users WHERE id=$1", other.ID)
	handler := Handler(service, "http://localhost:5173", false, &products.Store{DB: pool})
	// Cookies and Origin headers match the requests made by the React form.
	send := func(method, path, body, token string, status int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Origin", "http://localhost:5173")
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.AddCookie(&http.Cookie{Name: cookieName, Value: token})
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, status, w.Body.String())
		}
		return w
	}
	send("POST", "/products", `{"title":"Camera"}`, "", 401)
	created := send("POST", "/products", `{"title":" Camera ","description":" Used camera "}`, ownerToken, 201)
	var product products.Product
	if err := json.Unmarshal(created.Body.Bytes(), &product); err != nil {
		t.Fatal(err)
	}
	if product.OwnerID != owner.ID || product.Title != "Camera" || product.Description != "Used camera" || product.ID == "" {
		t.Fatalf("unexpected saved product: %+v", product)
	}
	path := "/products/" + product.ID
	if created.Header().Get("Location") != path {
		t.Fatal("missing product Location")
	}
	// A separate GET proves the saved row can be retrieved, not just echoed.
	loaded := send("GET", path, "", ownerToken, 200)
	var saved products.Product
	if err := json.Unmarshal(loaded.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if saved != product {
		t.Fatalf("retrieved product differs: %+v", saved)
	}
	send("GET", path, "", otherToken, 404)
	send("GET", path, "", "", 401)
	send("GET", "/products/not-a-uuid", "", ownerToken, 404)
	send("POST", "/products", `{"title":"Camera","owner_id":"`+other.ID+`"}`, ownerToken, 400)
	// Invalid text, unknown fields, malformed JSON, and extra JSON must not create rows.
	for _, body := range []string{
		`{"title":"   "}`, `{"title":"` + strings.Repeat("x", 121) + `"}`,
		`{"title":"Valid","description":"` + strings.Repeat("x", 5001) + `"}`,
		`{"title":`, `{"title":"Valid"} {}`,
	} {
		send("POST", "/products", body, ownerToken, 400)
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM products WHERE owner_id=$1", owner.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("invalid requests persisted products: count=%d", count)
	}
}
