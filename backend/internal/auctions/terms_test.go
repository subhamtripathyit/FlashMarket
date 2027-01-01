// Tests the currency, price, start time, and duration rules for draft terms.

package auctions

import (
	"testing"
	"time"
)

// These boundaries encode the proposed USD, future-start, one-hour rules.
func TestValidateTerms(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	valid := Terms{"USD", 100, now.Add(time.Minute), now.Add(time.Minute + time.Hour)}
	if err := ValidateTerms(valid, now); err != nil {
		t.Fatal(err)
	}
	cases := []Terms{
		{"EUR", 100, valid.StartsAt, valid.EndsAt},
		{"USD", 0, valid.StartsAt, valid.EndsAt},
		{"USD", 100, now, valid.EndsAt},
		{"USD", 100, valid.StartsAt, valid.EndsAt.Add(-time.Nanosecond)},
	}
	for _, terms := range cases {
		if err := ValidateTerms(terms, now); err != ErrInvalidTerms {
			t.Fatalf("accepted invalid terms %+v: %v", terms, err)
		}
	}
}
