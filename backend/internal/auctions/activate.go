// Moves due scheduled auctions to Active in bounded PostgreSQL batches.

package auctions

import "context"

// ActivateDue moves scheduled auctions into their open window. Each call
// changes at most one batch so the worker can bound its database work.
func (s *Store) ActivateDue(ctx context.Context, limit int) (int64, error) {
	if limit <= 0 {
		return 0, nil
	}

	// Skip rows held by another transaction so workers can make progress
	// independently. Check the database clock again when updating each row.
	result, err := s.DB.Exec(ctx, `
        WITH due AS (
            SELECT id FROM auctions
            WHERE status = 'scheduled'
              AND starts_at <= statement_timestamp()
              AND ends_at > statement_timestamp()
            ORDER BY starts_at, id
            LIMIT $1
            FOR UPDATE SKIP LOCKED
        )
        UPDATE auctions AS a SET status = 'active'
        FROM due
        WHERE a.id = due.id
          AND a.starts_at <= clock_timestamp()
          AND a.ends_at > clock_timestamp()
    `, limit)
	return result.RowsAffected(), err
}
