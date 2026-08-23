package handovertoken

import (
	"context"
	"fmt"

	"github.com/LYH2263/go-handovertoken/internal/validate"
)

// RenewLease 在消费前续期租约。
func (s *Service) RenewLease(ctx context.Context, req RenewRequest) (Token, error) {
	if err := ctx.Err(); err != nil {
		return Token{}, err
	}
	if err := validate.NonEmpty("id", req.ID); err != nil {
		return Token{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return Token{}, ErrClosed
	}
	rec, ok := s.tokens.Get(req.ID)
	if !ok {
		return Token{}, ErrNotFound
	}
	if err := checkSecret(req.Secret, rec.secret); err != nil {
		return Token{}, err
	}
	ttl := s.normalizeTTL(req.TTL)
	now := s.now()
	if err := rec.renewLease(ttl, s.policy.MaxRenew, now); err != nil {
		return Token{}, err
	}
	s.metrics.Renew()
	s.auditLog("renew", req.ID)
	if s.disk != nil {
		_ = s.disk.PutToken(tokenToRecord(rec.view(), rec.secret))
	}
	return rec.view(), nil
}
