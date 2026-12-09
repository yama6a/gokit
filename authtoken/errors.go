package authtoken

import "errors"

// ErrExpired means the session is at or past its expiry time.
var ErrExpired = errors.New("authtoken: session expired")
