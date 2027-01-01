// Tests password hashing and email normalization.

package auth

import "testing"

// Check that a stored hash accepts the correct password and rejects invalid input.
func TestPasswordHash(t *testing.T) {
	encoded, err := hashPassword("a long test password")
	if err != nil {
		t.Fatal(err)
	}
	if encoded == "a long test password" || !checkPassword(encoded, "a long test password") {
		t.Fatal("password hash did not verify")
	}
	if checkPassword(encoded, "wrong password") || checkPassword("invalid", "a long test password") {
		t.Fatal("invalid password or hash was accepted")
	}
}

// Check that email spelling and whitespace map to one account key.
func TestNormalizeEmail(t *testing.T) {
	email, err := normalizeEmail("  Seller@Example.COM ")
	if err != nil || email != "seller@example.com" {
		t.Fatalf("got %q, %v", email, err)
	}
	for _, invalid := range []string{"", "not-an-email", "Name <x@example.com>"} {
		if _, err := normalizeEmail(invalid); err == nil {
			t.Fatalf("accepted %q", invalid)
		}
	}
}
