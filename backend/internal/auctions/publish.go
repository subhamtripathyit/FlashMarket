// Schedules an eligible draft after checking ownership and its start time under a PostgreSQL row lock.

package auctions

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

var ErrAlreadyPublished = errors.New("auction already published")

// Publish schedules a private draft. Lock both records so an edit, a second
// publisher or a change of product owner cannot slip between our checks.
func (s *Store) Publish(ctx context.Context, sellerID, auctionID string) (Auction, error) {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return Auction{}, err
	}
	defer tx.Rollback(ctx)

	// Hide drafts unless the caller owns both the auction and its product.
	var a Auction
	err = tx.QueryRow(ctx, `
 SELECT a.id,a.product_id,a.seller_id,a.status
 FROM auctions a JOIN products p ON p.id=a.product_id
 WHERE a.id::text=$1 AND a.seller_id::text=$2 AND p.owner_id=a.seller_id
 FOR UPDATE OF a,p`, auctionID, sellerID).Scan(&a.ID, &a.ProductID, &a.SellerID, &a.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return Auction{}, ErrNotFound
	}
	if err != nil {
		return Auction{}, err
	}
	if a.Status != "draft" {
		return Auction{}, ErrAlreadyPublished
	}

	// Read the database clock after locking. A draft can have no terms yet,
	// or its previously valid start time may have passed since the last edit.
	err = tx.QueryRow(ctx, `
 UPDATE auctions SET status='scheduled'
 WHERE id=$1 AND starts_at > clock_timestamp()
 RETURNING status`, a.ID).Scan(&a.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return Auction{}, ErrInvalidTerms
	}
	if err != nil {
		return Auction{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Auction{}, err
	}
	return a, nil
}
