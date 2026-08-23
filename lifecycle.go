package handovertoken

// ShutdownExport 关闭前导出 JSON 快照（供守护进程收尾）。
func (s *Service) ShutdownExport(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	if err := s.exportJSONLocked(path); err != nil {
		return err
	}
	s.closed = true
	if s.audit != nil {
		_ = s.audit.Close()
	}
	if s.disk != nil {
		return s.disk.Close()
	}
	return nil
}

// Close 关闭服务。
func (s *Service) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	s.watchers.closeAll()
	if s.audit != nil {
		_ = s.audit.Close()
	}
	if s.disk != nil {
		return s.disk.Close()
	}
	return nil
}

// Closed 是否已关闭。
func (s *Service) Closed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

// Options 返回配置副本。
func (s *Service) Options() Options {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.opts
}
