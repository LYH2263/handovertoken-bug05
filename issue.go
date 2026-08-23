package handovertoken

import (
	"context"
	"fmt"

	"github.com/LYH2263/go-handovertoken/internal/clone"
	"github.com/LYH2263/go-handovertoken/internal/validate"
)

// Issue 签发一次性移交令牌。
func (s *Service) Issue(ctx context.Context, req IssueRequest) (*IssueResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validate.NonEmpty("subject", req.Subject); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if err := validate.NonEmpty("issuer", req.Issuer); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, ErrClosed
	}
	if err := s.validatePayload(req.Payload); err != nil {
		return nil, err
	}
	ttl := s.normalizeTTL(req.TTL)
	now := s.now()
	secret, err := newSecret()
	if err != nil {
		return nil, err
	}
	tok := Token{
		ID:             s.nextTokenID(),
		Subject:        req.Subject,
		Issuer:         req.Issuer,
		Holder:         req.Holder,
		Payload:        clone.Bytes(req.Payload),
		State:          StateIssued,
		IssuedAt:       now,
		LeaseExpiresAt: now.Add(ttl),
		TTL:            ttl,
	}
	rec := newTokenRecord(tok, secret)
	rec.markLeased(ttl, now)
	s.tokens.Put(rec)
	s.metrics.Issue()
	s.auditLog("issue", tok.ID)
	if s.disk != nil {
		_ = s.disk.PutToken(tokenToRecord(rec.view(), secret))
	}
	return &IssueResult{Token: rec.view(), Secret: secret}, nil
}
