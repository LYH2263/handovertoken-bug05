package handovertoken

// Stats 返回运行统计。
func (s *Service) Stats() ServiceStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	return ServiceStats{
		Issued:    s.metrics.IssueCount(),
		Consumed:  s.metrics.ConsumeCount(),
		Renewed:   s.metrics.RenewCount(),
		Revoked:   s.metrics.RevokeCount(),
		Expired:   s.metrics.ExpireCount(),
		Active:    s.tokens.ActiveCount(s.now()),
		Watchers:  s.watchers.Count(),
		SweepRuns: s.metrics.SweepCount(),
	}
}

// Health 健康检查。
func (s *Service) Health() Health {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Health{
		OK:       !s.closed,
		Closed:   s.closed,
		Active:   s.tokens.ActiveCount(s.now()),
		Watchers: s.watchers.Count(),
	}
}
