package errs

import "errors"

var (
	ErrClosed      = errors.New("handovertoken: closed")
	ErrNotFound    = errors.New("handovertoken: not found")
	ErrInvalid     = errors.New("handovertoken: invalid argument")
	ErrDuplicate   = errors.New("handovertoken: duplicate")
	ErrSecret      = errors.New("handovertoken: bad secret")
	ErrState       = errors.New("handovertoken: bad state")
	ErrExpired     = errors.New("handovertoken: expired")
	ErrConsumed    = errors.New("handovertoken: already consumed")
	ErrRevoked     = errors.New("handovertoken: revoked")
	ErrRenewLimit  = errors.New("handovertoken: renew limit")
	ErrPayloadSize = errors.New("handovertoken: payload too large")
)
