// Package authtoken issues random bearer tokens, hashes them for storage and holds the lifetime rule of a sign-in session.
package authtoken

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"time"
)

const (
	// SessionTTL is how long a session lasts after its last renewal.
	SessionTTL = 30 * 24 * time.Hour
	// RenewAfter caps renewal at one write per session per hour. A write on every request would turn each
	// read into an UPDATE.
	RenewAfter = time.Hour
)

// New returns 32 random bytes as 43 characters of unpadded base64url.
func New() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // never fails since Go 1.24

	return base64.RawURLEncoding.EncodeToString(b)
}

// Hash returns the SHA-256 of token. A store keeps the hash, never the token.
func Hash(token string) []byte {
	sum := sha256.Sum256([]byte(token))

	return sum[:]
}

// Check returns ErrExpired when now is not before expiresAt. It returns renew true when the session was last
// used RenewAfter or longer ago. The caller then stores now and now.Add(SessionTTL).
func Check(lastUsedAt, expiresAt, now time.Time) (renew bool, err error) {
	if !now.Before(expiresAt) {
		return false, ErrExpired
	}

	return now.Sub(lastUsedAt) >= RenewAfter, nil
}
