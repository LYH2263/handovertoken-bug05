package handovertoken

// Get 按 ID 查询令牌。
func (s *Service) Get(id string) (Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return Token{}, ErrClosed
	}
	rec, ok := s.tokens.Get(id)
	if !ok {
		return Token{}, ErrNotFound
	}
	return rec.view(), nil
}

// ListActive 列出仍有效的令牌。
func (s *Service) ListActive() []Token {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tokens.ListActive(s.now())
}

// ListBySubject 按主题列出令牌。
func (s *Service) ListBySubject(subject string) []Token {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tokens.ListBySubject(subject)
}

// ExportSubjectOrder 导出某主题下的令牌 ID 顺序（副本）。
func (s *Service) ExportSubjectOrder(subject string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tokens.ExportSubjectOrder(subject)
}

// ListAll 返回全部令牌快照。
func (s *Service) ListAll() []Token {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tokens.All()
}
