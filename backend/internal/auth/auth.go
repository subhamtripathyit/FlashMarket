// Registers users, verifies passwords, and creates, looks up, or revokes PostgreSQL-backed sessions.

package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"
)

var (
	ErrInvalidInput       = errors.New("invalid account input")
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthenticated    = errors.New("not authenticated")
)

// SessionLifetime is the fixed lifetime for each login session.
const SessionLifetime = 7 * 24 * time.Hour

// User is the public account data returned by the API. Password hashes stay in PostgreSQL.
type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// Service stores accounts and sessions in the authoritative PostgreSQL database.
type Service struct {
	db *pgxpool.Pool
}

// New creates an auth service using the API's existing connection pool.
func New(db *pgxpool.Pool) *Service { return &Service{db: db} }

// normalizeEmail gives registration and login the same case-insensitive account key.
func normalizeEmail(value string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(value))
	// Require a bare email address. An address with a display name is not a valid account identifier here.
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || len(email) > 254 {
		return "", ErrInvalidInput
	}
	return email, nil
}

// validPassword enforces the input bounds before running the costly password hash.
func validPassword(password string) bool {
	return len(password) >= 12 && len(password) <= 1024
}

// hashPassword stores a random salt and Argon2id hash, never the plaintext password.
// The v1 prefix identifies these fixed hashing parameters for future migrations.
func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	// The random salt makes identical passwords produce different stored hashes.
	hash := argon2.IDKey([]byte(password), salt, 3, 64*1024, 1, 32)
	return "v1$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(hash), nil
}

// checkPassword recomputes the hash and compares it without a timing-dependent byte check.
func checkPassword(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 3 || parts[0] != "v1" {
		return false
	}
	salt, saltErr := base64.RawStdEncoding.DecodeString(parts[1])
	expected, hashErr := base64.RawStdEncoding.DecodeString(parts[2])
	if saltErr != nil || hashErr != nil || len(salt) != 16 || len(expected) != 32 {
		return false
	}
	// Use the original salt and settings to check whether the submitted password matches.
	actual := argon2.IDKey([]byte(password), salt, 3, 64*1024, 1, 32)
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

// newToken returns a random cookie value and its digest; only the digest goes into PostgreSQL.
func newToken() (string, []byte, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	digest := sha256.Sum256([]byte(token))
	return token, digest[:], nil
}

// tokenHash turns a presented cookie value into the database lookup key.
func tokenHash(token string) []byte {
	digest := sha256.Sum256([]byte(token))
	return digest[:]
}

// Register creates the user and their first session atomically, so neither exists alone.
func (s *Service) Register(ctx context.Context, emailInput, password string) (User, string, error) {
	email, err := normalizeEmail(emailInput)
	if err != nil || !validPassword(password) {
		return User{}, "", ErrInvalidInput
	}
	passwordHash, err := hashPassword(password)
	if err != nil {
		return User{}, "", err
	}
	token, digest, err := newToken()
	if err != nil {
		return User{}, "", err
	}
	// Group the user insert and session insert so a failure leaves no half-created account.
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return User{}, "", err
	}
	// Roll back on an early return. After a successful commit, this cleanup has no effect.
	defer tx.Rollback(ctx)
	var user User
	err = tx.QueryRow(ctx, `INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id, email`, email, passwordHash).Scan(&user.ID, &user.Email)
	if err != nil {
		var pgErr *pgconn.PgError
		// PostgreSQL enforces unique emails, even when two registrations happen at once.
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return User{}, "", ErrEmailTaken
		}
		return User{}, "", err
	}
	_, err = tx.Exec(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`, digest, user.ID, time.Now().Add(SessionLifetime))
	if err != nil {
		return User{}, "", err
	}
	// Only return the browser token after PostgreSQL has saved both records.
	if err = tx.Commit(ctx); err != nil {
		return User{}, "", err
	}
	return user, token, nil
}

// Login checks the stored password hash, then creates a new revocable session.
func (s *Service) Login(ctx context.Context, emailInput, password string) (User, string, error) {
	email, err := normalizeEmail(emailInput)
	if err != nil {
		return User{}, "", ErrInvalidCredentials
	}
	var user User
	var encoded string
	// Load the account and stored password hash using the normalized email.
	err = s.db.QueryRow(ctx, `SELECT id, email, password_hash FROM users WHERE email = $1`, email).Scan(&user.ID, &user.Email, &encoded)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, "", ErrInvalidCredentials
	}
	if err != nil {
		return User{}, "", err
	}
	// Use the same invalid-credentials result for an unknown email and a wrong password.
	if !checkPassword(encoded, password) {
		return User{}, "", ErrInvalidCredentials
	}
	token, digest, err := newToken()
	if err != nil {
		return User{}, "", err
	}
	_, err = s.db.Exec(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`, digest, user.ID, time.Now().Add(SessionLifetime))
	if err != nil {
		return User{}, "", err
	}
	return user, token, nil
}

// CurrentUser returns the account only while the presented session is unexpired.
func (s *Service) CurrentUser(ctx context.Context, token string) (User, error) {
	if token == "" {
		return User{}, ErrUnauthenticated
	}
	var user User
	// Look up the hash of the cookie and join it to the owning account. Expired sessions are filtered out here.
	err := s.db.QueryRow(ctx, `SELECT u.id, u.email FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.token_hash = $1 AND s.expires_at > now()`, tokenHash(token)).Scan(&user.ID, &user.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUnauthenticated
	}
	if err != nil {
		return User{}, fmt.Errorf("lookup session: %w", err)
	}
	return user, nil
}

// Logout revokes the presented session; repeating logout is harmless.
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	// Deleting the session makes the cookie unusable even if a browser still sends it.
	_, err := s.db.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash(token))
	return err
}
