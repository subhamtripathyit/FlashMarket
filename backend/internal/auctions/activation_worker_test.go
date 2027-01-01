// Tests that the activation worker retries after a failure and stops when canceled.

package auctions

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestActivationWorkerRetriesAndStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := make(chan struct{}, 2)
	done := make(chan struct{})
	go func() {
		defer close(done)
		runActivation(ctx, 10*time.Millisecond, func(check context.Context, limit int) (int64, error) {
			select {
			case calls <- struct{}{}:
			case <-check.Done():
			}
			return 0, errors.New("temporary database failure")
		})
	}()
	// Even after a failed check, a later tick must attempt activation again.
	timeout := time.After(5 * time.Second)
	for range 2 {
		select {
		case <-calls:
		case <-timeout:
			t.Fatal("worker did not retry")
		}
	}
	cancel()
	select {
	case <-done:
	case <-timeout:
		t.Fatal("worker did not stop after cancellation")
	}
}
