package handovertoken

import "github.com/LYH2263/go-handovertoken/internal/errs"

var (
	ErrClosed      = errs.ErrClosed
	ErrNotFound    = errs.ErrNotFound
	ErrInvalid     = errs.ErrInvalid
	ErrDuplicate   = errs.ErrDuplicate
	ErrSecret      = errs.ErrSecret
	ErrState       = errs.ErrState
	ErrExpired     = errs.ErrExpired
	ErrConsumed    = errs.ErrConsumed
	ErrRevoked     = errs.ErrRevoked
	ErrRenewLimit  = errs.ErrRenewLimit
	ErrPayloadSize = errs.ErrPayloadSize
)
