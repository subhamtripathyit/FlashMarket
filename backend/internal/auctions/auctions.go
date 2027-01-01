// Creates auction drafts for owned products and retrieves auctions by seller and auction ID.

package auctions

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrProductNotOwned = errors.New("product not owned")
var ErrNotFound = errors.New("auction not found")

// Auction is the owned auction. Price and timing are intentionally absent
// until the seller supplies terms in a later, reviewed phase.
type Auction struct {
	ID        string `json:"id"`
	ProductID string `json:"product_id"`
	SellerID  string `json:"seller_id"`
	Status    string `json:"status"`
}

// Store uses the same PostgreSQL pool as the rest of the Go API.
type Store struct{ DB *pgxpool.Pool }

// CreateDraft inserts only when the requested product belongs to this seller.
// The owner check is in the INSERT statement, so a separate read cannot race
// with a change to product ownership.
func (s *Store) CreateDraft(ctx context.Context, sellerID, productID string) (Auction, error) {
	var a Auction
	err := s.DB.QueryRow(ctx, `
        INSERT INTO auctions (product_id, seller_id)
        SELECT id, owner_id FROM products
        WHERE id::text = $1 AND owner_id::text = $2
        RETURNING id, product_id, seller_id, status
    `, productID, sellerID).Scan(&a.ID, &a.ProductID, &a.SellerID, &a.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return Auction{}, ErrProductNotOwned
	}
	return a, err
}

// GetOwned requires both the auction ID and signed-in seller ID. It returns
// the same not-found result for a missing draft and another seller's draft.
func (s *Store) GetOwned(ctx context.Context, sellerID, auctionID string) (Auction, error) {
	var a Auction
	err := s.DB.QueryRow(ctx, `
        SELECT id, product_id, seller_id, status FROM auctions
        WHERE id::text = $1 AND seller_id::text = $2 AND status IN ('draft','scheduled','active')
    `, auctionID, sellerID).Scan(&a.ID, &a.ProductID, &a.SellerID, &a.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return Auction{}, ErrNotFound
	}
	return a, err
}
