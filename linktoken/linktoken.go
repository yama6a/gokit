// Package linktoken signs the tokens of mailed links as base64url(payload) "." base64url(HMAC-SHA256).
// A token holds claims that the caller defines. The caller checks expiry and the account
// state that the claims name. Nothing about a token is stored.
package linktoken

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// MinSecretLength is the shortest secret New accepts, in bytes.
const MinSecretLength = 32

// ErrInvalid is returned for a token that is malformed or forged.
var ErrInvalid = errors.New("invalid or expired token")

// Signer issues and checks tokens with one secret.
type Signer struct {
	secret []byte
}

// New returns a Signer for secret, which must hold at least MinSecretLength bytes.
func New(secret []byte) (Signer, error) {
	if len(secret) < MinSecretLength {
		return Signer{}, fmt.Errorf("token secret has %d bytes, needs at least %d", len(secret), MinSecretLength)
	}
	return Signer{secret: secret}, nil
}

// Sign returns the token for claims, which must marshal to JSON.
func (s Signer) Sign(claims any) string {
	payload, _ := json.Marshal(claims) //nolint:errchkjson // callers pass structs of strings and ints
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	return encoded + "." + base64.RawURLEncoding.EncodeToString(s.mac(encoded))
}

// Parse checks the MAC of token, then decodes its payload into claims.
// The error matches ErrInvalid.
func (s Signer) Parse(token string, claims any) error {
	encoded, sig, found := strings.Cut(token, ".")
	if !found {
		return ErrInvalid
	}
	got, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil || !hmac.Equal(got, s.mac(encoded)) {
		return ErrInvalid
	}
	payload, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return ErrInvalid
	}
	if err := json.Unmarshal(payload, claims); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	return nil
}

func (s Signer) mac(encoded string) []byte {
	m := hmac.New(sha256.New, s.secret)
	m.Write([]byte(encoded))
	return m.Sum(nil)
}
