package authtoken

import (
	"encoding/hex"
	"errors"
	"testing"
	"time"
)

func TestCheck(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name      string
		lastUsed  time.Time
		expiresAt time.Time
		renew     bool
		err       error
	}{
		{"fresh session", now.Add(-time.Minute), now.Add(SessionTTL), false, nil},
		{"just under RenewAfter", now.Add(-RenewAfter + time.Nanosecond), now.Add(SessionTTL), false, nil},
		{"exactly RenewAfter", now.Add(-RenewAfter), now.Add(SessionTTL), true, nil},
		{"one nanosecond before expiry", now.Add(-time.Minute), now.Add(time.Nanosecond), false, nil},
		{"exactly expiresAt", now.Add(-time.Minute), now, false, ErrExpired},
		{"after expiresAt", now.Add(-RenewAfter), now.Add(-time.Second), false, ErrExpired},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			renew, err := Check(tt.lastUsed, tt.expiresAt, now)
			if !errors.Is(err, tt.err) {
				t.Fatalf("err = %v, want %v", err, tt.err)
			}
			if renew != tt.renew {
				t.Errorf("renew = %v, want %v", renew, tt.renew)
			}
		})
	}
}

func TestNew(t *testing.T) {
	t.Parallel()
	a, b := New(), New()
	if len(a) != 43 {
		t.Errorf("len = %d, want 43", len(a))
	}
	if a == b {
		t.Error("two calls returned the same token")
	}
}

func TestHash(t *testing.T) {
	t.Parallel()
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got := hex.EncodeToString(Hash("abc")); got != want {
		t.Errorf("Hash(abc) = %s, want %s", got, want)
	}
}
