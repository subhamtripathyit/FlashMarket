// Validates, saves, and retrieves auction prices and schedules. Only draft terms can be edited.

package auctions

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrInvalidTerms = errors.New("invalid auction terms")

// Terms are expressed in integer cents and absolute instants. A decimal
// floating-point price could introduce rounding errors, so it is not used.
type Terms struct {
	Currency        string    `json:"currency"`
	StartPriceMinor int64     `json:"start_price_minor"`
	StartsAt        time.Time `json:"starts_at"`
	EndsAt          time.Time `json:"ends_at"`
}

// GetTerms returns nil for an owned draft whose terms have not been set.
// Missing drafts and other sellers' drafts both return ErrNotFound.
func (s *Store) GetTerms(ctx context.Context, sellerID, auctionID string) (*Terms, error) {
	var currency *string
	var price *int64
	var start, end *time.Time
	err := s.DB.QueryRow(ctx, `SELECT currency,start_price_minor,starts_at,ends_at FROM auctions
 WHERE id::text=$1 AND seller_id::text=$2 AND status IN ('draft','scheduled','active')`, auctionID, sellerID).Scan(&currency, &price, &start, &end)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if currency == nil {
		return nil, nil
	}
	return &Terms{Currency: *currency, StartPriceMinor: *price, StartsAt: *start, EndsAt: *end}, nil
}

// ScheduledDraft is the saved draft plus its complete price and time terms.
// Its status remains draft: saving terms does not publish an auction.
type ScheduledDraft struct {
	Auction
	Terms
}

// ValidateTerms applies today's proposed rules. The caller supplies the
// current time so boundary cases can be tested without waiting on a clock.
func ValidateTerms(terms Terms, now time.Time) error {
	if terms.Currency != "USD" || terms.StartPriceMinor <= 0 ||
		!terms.StartsAt.After(now) || terms.EndsAt.Before(terms.StartsAt.Add(time.Hour)) {
		return ErrInvalidTerms
	}
	return nil
}

// SetTerms checks ownership and validation again within PostgreSQL. The SQL
// clock prevents a request from saving a start time that has already passed
// while it waited for the database, even if Go validated it earlier.
func (s *Store) SetTerms(ctx context.Context, sellerID, auctionID string, terms Terms) (ScheduledDraft, error) {
	if err := ValidateTerms(terms, time.Now().UTC()); err != nil {
		return ScheduledDraft{}, err
	}
	var saved ScheduledDraft
	err := s.DB.QueryRow(ctx, `
        UPDATE auctions
        SET currency=$3, start_price_minor=$4, starts_at=$5, ends_at=$6
        WHERE id::text=$1 AND seller_id::text=$2 AND status='draft'
          AND $5 > clock_timestamp()
        RETURNING id, product_id, seller_id, status,
                  currency, start_price_minor, starts_at, ends_at
    `, auctionID, sellerID, terms.Currency, terms.StartPriceMinor,
		terms.StartsAt, terms.EndsAt).Scan(
		&saved.ID, &saved.ProductID, &saved.SellerID, &saved.Status,
		&saved.Currency, &saved.StartPriceMinor, &saved.StartsAt, &saved.EndsAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ScheduledDraft{}, ErrNotFound
	}
	return saved, err
}
