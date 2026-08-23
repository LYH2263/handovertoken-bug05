package handovertoken

import "time"

func (s *Service) normalizeTTL(ttl time.Duration) time.Duration {
	if ttl <= 0 {
		ttl = s.policy.DefaultTTL
	}
	if s.policy.MaxTTL > 0 && ttl > s.policy.MaxTTL {
		ttl = s.policy.MaxTTL
	}
	return ttl
}

func (s *Service) validatePayload(payload []byte) error {
	if len(payload) > s.policy.MaxPayload {
		return ErrPayloadSize
	}
	return nil
}

func (s *Service) Policy() IssuePolicy {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.policy
}

func (s *Service) SetPolicy(p IssuePolicy) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p.DefaultTTL > 0 {
		s.policy.DefaultTTL = p.DefaultTTL
	}
	if p.MaxTTL > 0 {
		s.policy.MaxTTL = p.MaxTTL
	}
	if p.MaxRenew > 0 {
		s.policy.MaxRenew = p.MaxRenew
	}
	if p.MaxPayload > 0 {
		s.policy.MaxPayload = p.MaxPayload
	}
}
