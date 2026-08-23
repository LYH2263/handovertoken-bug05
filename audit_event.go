package handovertoken

// AuditTrail 返回最近审计相关计数（基于 metrics）。
type AuditTrail struct {
	Issued   int64 `json:"issued"`
	Consumed int64 `json:"consumed"`
	Renewed  int64 `json:"renewed"`
	Revoked  int64 `json:"revoked"`
}

func (s *Service) AuditTrail() AuditTrail {
	st := s.Stats()
	return AuditTrail{
		Issued:   st.Issued,
		Consumed: st.Consumed,
		Renewed:  st.Renewed,
		Revoked:  st.Revoked,
	}
}
