package handovertoken

import (
	"context"
	"fmt"

	"github.com/LYH2263/go-handovertoken/internal/validate"
)

// Revoke 撤销令牌并通知监听器。
func (s *Service) Revoke(ctx context.Context, req RevokeRequest) (Token, error) {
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
	if rec.token.State == StateConsumed {
		return Token{}, ErrConsumed
	}
	if rec.token.State == StateRevoked {
		return rec.view(), nil
	}
	now := s.now()
	actor := req.Actor
	if actor == "" {
		actor = "system"
	}
	rec.revoke(req.Reason, actor, now)
	s.metrics.Revoke()
	s.auditLog("revoke", req.ID)
	evt := RevocationEvent{
		TokenID:   rec.token.ID,
		Subject:   rec.token.Subject,
		Reason:    req.Reason,
		Actor:     actor,
		RevokedAt: now,
	}
	s.watchers.Dispatch(evt)
	if s.disk != nil {
		_ = s.disk.PutToken(tokenToRecord(rec.view(), ""))
	}
	return rec.view(), nil
}
