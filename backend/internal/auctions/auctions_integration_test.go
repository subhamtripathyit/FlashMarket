// Exercises draft ownership, terms, publishing, and activation against real PostgreSQL.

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
	t.Cleanup(db.Close)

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
	if _, err := store.Publish(ctx, owner, created.ID); err != ErrInvalidTerms {
		t.Fatalf("published without terms: %v", err)
	}
	loaded, err := store.GetOwned(ctx, owner, created.ID)
	if err != nil || loaded != created {
		t.Fatalf("saved draft mismatch: %+v %v", loaded, err)
	}
	if _, err := store.GetOwned(ctx, other, created.ID); err != ErrNotFound {
		t.Fatalf("other seller read draft: %v", err)
	}

	// Terms can be saved only by the draft owner. Saving them must leave the
	// auction in draft status; publishing is a separate future action.
	start := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
	terms := Terms{Currency: "USD", StartPriceMinor: 1250, StartsAt: start, EndsAt: start.Add(time.Hour)}
	if _, err := store.SetTerms(ctx, other, created.ID, terms); err != ErrNotFound {
		t.Fatalf("other seller changed terms: %v", err)
	}
	saved, err := store.SetTerms(ctx, owner, created.ID, terms)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Status != "draft" || saved.StartPriceMinor != 1250 || saved.Currency != "USD" ||
		!saved.StartsAt.Equal(start) || !saved.EndsAt.Equal(start.Add(time.Hour)) {
		t.Fatalf("terms did not persist: %+v", saved)
	}
	var currency string
	if err := db.QueryRow(ctx, "SELECT currency FROM auctions WHERE id=$1", created.ID).Scan(&currency); err != nil || currency != "USD" {
		t.Fatalf("database terms differ: %q %v", currency, err)
	}
	// The database constraint also rejects an incomplete set of terms when a
	// caller bypasses Go validation.
	if _, err := db.Exec(ctx, "UPDATE auctions SET ends_at=NULL WHERE id=$1", created.ID); err == nil {
		t.Fatal("database accepted incomplete terms")
	}

	// Simulate a draft left untouched until after its start time.
	if _, err := db.Exec(ctx, "UPDATE auctions SET starts_at=now()-interval '1 hour' WHERE id=$1", created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Publish(ctx, owner, created.ID); err != ErrInvalidTerms {
		t.Fatalf("expired start: %v", err)
	}
	if _, err := store.SetTerms(ctx, owner, created.ID, terms); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Publish(ctx, other, created.ID); err != ErrNotFound {
		t.Fatalf("wrong seller: %v", err)
	}

	// A successful publication must persist and block repeated publication and edits.
	published, err := store.Publish(ctx, owner, created.ID)
	if err != nil || published.Status != "scheduled" {
		t.Fatalf("publish: %+v %v", published, err)
	}
	if _, err := store.Publish(ctx, owner, created.ID); err != ErrAlreadyPublished {
		t.Fatalf("repeat: %v", err)
	}
	terms.StartPriceMinor++
	if _, err := store.SetTerms(ctx, owner, created.ID, terms); err != ErrNotFound {
		t.Fatalf("scheduled edit: %v", err)
	}

	// Drive the windows with database time so the test never waits for a timer.
	// Check this fixture's state rather than counts across the entire database.
	checkActivation := func(want string) {
		t.Helper()
		if _, err := store.ActivateDue(ctx, 100); err != nil {
			t.Fatal(err)
		}
		got, err := store.GetOwned(ctx, owner, created.ID)
		if err != nil || got.Status != want {
			t.Fatalf("activation status = %q, want %q (error: %v)", got.Status, want, err)
		}
	}
	checkActivation("scheduled")
	if _, err := db.Exec(ctx, "UPDATE auctions SET starts_at=now()-interval '3 hours', ends_at=now()-interval '1 hour' WHERE id=$1", created.ID); err != nil {
		t.Fatal(err)
	}
	checkActivation("scheduled")
	if _, err := db.Exec(ctx, "UPDATE auctions SET starts_at=now()-interval '1 minute', ends_at=now()+interval '1 hour' WHERE id=$1", created.ID); err != nil {
		t.Fatal(err)
	}
	checkActivation("active")
	if count, err := store.ActivateDue(ctx, 100); err != nil || count != 0 {
		t.Fatalf("repeat activation: %d, %v", count, err)
	}
	if _, err := store.GetTerms(ctx, owner, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetTerms(ctx, owner, created.ID, terms); err != ErrNotFound {
		t.Fatalf("active edit: %v", err)
	}
}
