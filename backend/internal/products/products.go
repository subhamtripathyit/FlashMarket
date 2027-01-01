// Validates and stores products in PostgreSQL and restricts retrieval to their owners.

package products

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
	"unicode/utf8"
)

var ErrInvalid = errors.New("invalid product")
var ErrNotFound = errors.New("product not found")

// Product contains the listing data and the account that owns it.
type Product struct {
	ID          string `json:"id"`
	OwnerID     string `json:"owner_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Store shares the API's PostgreSQL connection pool across product requests.
type Store struct{ DB *pgxpool.Pool }

// Create receives the owner from the authenticated handler, validates the text,
// and returns the row PostgreSQL saved.
func (s *Store) Create(ctx context.Context, owner, title, description string) (Product, error) {
	// Normalize outer whitespace, then count Unicode characters rather than bytes.
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	if title == "" || utf8.RuneCountInString(title) > 120 || utf8.RuneCountInString(description) > 5000 {
		return Product{}, ErrInvalid
	}
	// Scan maps the returned database columns into the API response fields.
	var p Product
	err := s.DB.QueryRow(ctx, "INSERT INTO products(owner_id,title,description) VALUES($1,$2,$3) RETURNING id,owner_id,title,description", owner, title, description).Scan(&p.ID, &p.OwnerID, &p.Title, &p.Description)
	return p, err
}

// Get includes ownership in the query so one account cannot read another's product.
func (s *Store) Get(ctx context.Context, owner, id string) (Product, error) {
	// Scan maps the returned database columns into the API response fields.
	var p Product
	err := s.DB.QueryRow(ctx, "SELECT id,owner_id,title,description FROM products WHERE id::text=$1 AND owner_id=$2", id, owner).Scan(&p.ID, &p.OwnerID, &p.Title, &p.Description)
	// Return the same error for missing products and products owned by someone else.
	// This prevents the endpoint from exposing another account's product existence.
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrNotFound
	}
	return p, err
}
