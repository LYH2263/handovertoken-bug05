package handovertoken

import "github.com/LYH2263/go-handovertoken/internal/store"

// Snapshot 保存内存状态到磁盘快照。
func (s *Service) Snapshot(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	recs := make([]store.TokenRecord, 0, len(s.tokens.byID))
	for _, rec := range s.tokens.byID {
		recs = append(recs, tokenToRecord(rec.view(), rec.secret))
	}
	snap := store.Snapshot{
		Namespace: s.opts.Namespace,
		Tokens:    recs,
	}
	return store.SaveSnapshot(path, snap)
}

// Restore 从快照恢复。
func (s *Service) Restore(path string) error {
	snap, err := store.LoadSnapshot(path)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens = newTokenRegistry()
	for _, rec := range snap.Tokens {
		tok := recordToToken(rec)
		tr := newTokenRecord(tok, rec.Secret)
		s.tokens.Put(tr)
	}
	if snap.Namespace != "" {
		s.opts.Namespace = snap.Namespace
	}
	return nil
}
