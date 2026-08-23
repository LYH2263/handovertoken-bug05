package handovertoken

import (
	"encoding/json"
	"os"
)

// ExportJSON 导出全部令牌到文件。
func (s *Service) ExportJSON(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.exportJSONLocked(path)
}

func (s *Service) exportJSONLocked(path string) error {
	tokens := s.tokens.All()
	stats := ServiceStats{
		Issued:    s.metrics.IssueCount(),
		Consumed:  s.metrics.ConsumeCount(),
		Renewed:   s.metrics.RenewCount(),
		Revoked:   s.metrics.RevokeCount(),
		Expired:   s.metrics.ExpireCount(),
		Active:    s.tokens.ActiveCount(s.now()),
		Watchers:  s.watchers.Count(),
		SweepRuns: s.metrics.SweepCount(),
	}
	payload := struct {
		Namespace string       `json:"namespace"`
		Stats     ServiceStats `json:"stats"`
		Tokens    []Token      `json:"tokens"`
	}{
		Namespace: s.opts.Namespace,
		Stats:     stats,
		Tokens:    tokens,
	}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
