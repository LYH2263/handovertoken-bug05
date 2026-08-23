package handovertoken

import (
	"context"
	"fmt"

	"github.com/LYH2263/go-handovertoken/internal/validate"
)

// Consume 一次性消费令牌。
func (s *Service) Consume(ctx context.Context, req ConsumeRequest) (*ConsumeResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validate.NonEmpty("id", req.ID); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if err := validate.NonEmpty("consumer", req.Consumer); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, ErrClosed
	}
	rec, ok := s.tokens.Get(req.ID)
	if !ok {
		return nil, ErrNotFound
	}
	if err := checkSecret(req.Secret, rec.secret); err != nil {
		return nil, err
	}
	now := s.now()
	if err := rec.consume(req.Consumer, now); err != nil {
		return &ConsumeResult{Token: rec.view(), Accepted: false, Message: err.Error()}, err
	}
	s.metrics.Consume()
	s.auditLog("consume", req.ID)
	if s.disk != nil {
		_ = s.disk.PutToken(tokenToRecord(rec.view(), ""))
	}
	return &ConsumeResult{Token: rec.view(), Accepted: true}, nil
}
