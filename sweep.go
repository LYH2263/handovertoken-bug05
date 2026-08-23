package handovertoken

import "context"

// SweepExpired 将过期令牌标记为 expired。
func (s *Service) SweepExpired(ctx context.Context) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return 0, ErrClosed
	}
	now := s.now()
	n := 0
	for _, rec := range s.tokens.byID {
		// 遍历过程中随时响应 ctx 取消（preStop 已 cancel 清理协程），
		// 避免扫完整张过期表才返回、Pod 被 SIGKILL。
		if err := ctx.Err(); err != nil {
			return n, err
		}
		st := rec.token.State
		if st != StateIssued && st != StateLeased {
			continue
		}
		if !rec.expired(now) {
			continue
		}
		rec.token.State = StateExpired
		s.metrics.Expire()
		n++
	}
	s.metrics.Sweep()
	return n, nil
}

// StartSweeper 后台定期清扫过期令牌。
func (s *Service) StartSweeper(ctx context.Context) {
	if s.sweepEvery <= 0 {
		return
	}
	ticker := newTicker(s.sweepEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _ = s.SweepExpired(ctx)
		}
	}
}
