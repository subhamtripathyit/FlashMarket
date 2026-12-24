package auctions

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"flashmarket/backend/internal/migrations"
)

// This test verifies real foreign keys and ownership in PostgreSQL. Without
// TEST_DATABASE_URL it skips, so normal offline unit tests still run.
func TestDraftOwnership(t *testing.T) {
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
	defer db.Close()

	// Give both sellers real user rows so all ownership checks exercise the
	// same foreign keys that production requests will use.
	makeUser := func(label string) string {
		t.Helper()
		var id string
		email := fmt.Sprintf("%s-%d@example.com", label, time.Now().UnixNano())
		if err := db.QueryRow(ctx, "INSERT INTO users(email,password_hash) VALUES($1,$2) RETURNING id", email, "test-only").Scan(&id); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = db.Exec(context.Background(), "DELETE FROM users WHERE id=$1", id) })
		return id
	}
	owner := makeUser("draft-owner")
	other := makeUser("draft-other")
	var productID string
	if err := db.QueryRow(ctx, "INSERT INTO products(owner_id,title) VALUES($1,$2) RETURNING id", owner, "Camera").Scan(&productID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), "DELETE FROM auctions WHERE product_id=$1", productID)
		_, _ = db.Exec(context.Background(), "DELETE FROM products WHERE id=$1", productID)
	})

	store := &Store{DB: db}
	if _, err := store.CreateDraft(ctx, other, productID); err != ErrProductNotOwned {
		t.Fatalf("other seller created draft: %v", err)
	}
	created, err := store.CreateDraft(ctx, owner, productID)
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == "" || created.ProductID != productID || created.SellerID != owner || created.Status != "draft" {
		t.Fatalf("wrong draft: %+v", created)
	}
	loaded, err := store.GetDraft(ctx, owner, created.ID)
	if err != nil || loaded != created {
		t.Fatalf("saved draft mismatch: %+v %v", loaded, err)
	}
	if _, err := store.GetDraft(ctx, other, created.ID); err != ErrNotFound {
		t.Fatalf("other seller read draft: %v", err)
	}
}
