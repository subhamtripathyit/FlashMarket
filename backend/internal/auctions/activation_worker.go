// Runs the activation check at startup and on a timer. Retries on the next tick and stops on cancellation.

package auctions

import (
	"context"
	"log"
	"time"
)

// RunActivation checks once at startup to catch auctions that became due
// while the API was offline. Each tick processes one batch of up to 100 rows.
func (s *Store) RunActivation(ctx context.Context) {
	runActivation(ctx, 5*time.Second, s.ActivateDue)
}

func runActivation(ctx context.Context, interval time.Duration, activate func(context.Context, int) (int64, error)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for ctx.Err() == nil {
		// Bound each database call and let the next tick retry transient failures.
		check, cancel := context.WithTimeout(ctx, interval)
		_, err := activate(check, 100)
		cancel()
		if err != nil && ctx.Err() == nil {
			log.Printf("auction activation check failed: %v", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
