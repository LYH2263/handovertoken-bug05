package handovertoken

import "time"

// TokenState 令牌生命周期状态。
type TokenState string

const (
	StateIssued   TokenState = "issued"
	StateLeased   TokenState = "leased"
	StateConsumed TokenState = "consumed"
	StateRevoked  TokenState = "revoked"
	StateExpired  TokenState = "expired"
)

// Token 对外可见的移交令牌视图。
type Token struct {
	ID             string        `json:"id"`
	Subject        string        `json:"subject"`
	Issuer         string        `json:"issuer"`
	Holder         string        `json:"holder"`
	Payload        []byte        `json:"payload"`
	State          TokenState    `json:"state"`
	IssuedAt       time.Time     `json:"issued_at"`
	LeaseExpiresAt time.Time     `json:"lease_expires_at"`
	ConsumedAt     time.Time     `json:"consumed_at,omitempty"`
	RevokedAt      time.Time     `json:"revoked_at,omitempty"`
	Consumer       string        `json:"consumer,omitempty"`
	RenewCount     int           `json:"renew_count"`
	TTL            time.Duration `json:"ttl"`
	RevokeReason   string        `json:"revoke_reason,omitempty"`
}

// IssueRequest 签发请求。
type IssueRequest struct {
	Subject string
	Issuer  string
	Holder  string
	Payload []byte
	TTL     time.Duration
}

// IssueResult 签发结果（含一次性密钥）。
type IssueResult struct {
	Token  Token  `json:"token"`
	Secret string `json:"secret"`
}

// ConsumeRequest 消费请求。
type ConsumeRequest struct {
	ID       string
	Secret   string
	Consumer string
}

// ConsumeResult 消费结果。
type ConsumeResult struct {
	Token    Token  `json:"token"`
	Accepted bool   `json:"accepted"`
	Message  string `json:"message,omitempty"`
}

// RenewRequest 续期请求。
type RenewRequest struct {
	ID     string
	Secret string
	TTL    time.Duration
}

// RevokeRequest 撤销请求。
type RevokeRequest struct {
	ID     string
	Reason string
	Actor  string
}

// RevocationEvent 撤销事件（推送给监听器）。
type RevocationEvent struct {
	TokenID   string    `json:"token_id"`
	Subject   string    `json:"subject"`
	Reason    string    `json:"reason"`
	Actor     string    `json:"actor"`
	RevokedAt time.Time `json:"revoked_at"`
}

// WatcherFilter 撤销监听过滤条件。
type WatcherFilter struct {
	SubjectPrefix string
	TokenID       string
}

// ServiceStats 运行统计。
type ServiceStats struct {
	Issued    int64 `json:"issued"`
	Consumed  int64 `json:"consumed"`
	Renewed   int64 `json:"renewed"`
	Revoked   int64 `json:"revoked"`
	Expired   int64 `json:"expired"`
	Active    int   `json:"active"`
	Watchers  int   `json:"watchers"`
	SweepRuns int64 `json:"sweep_runs"`
}

// Health 健康摘要。
type Health struct {
	OK       bool `json:"ok"`
	Closed   bool `json:"closed"`
	Active   int  `json:"active"`
	Watchers int  `json:"watchers"`
}

// IssuePolicy 签发策略。
type IssuePolicy struct {
	DefaultTTL time.Duration
	MaxTTL     time.Duration
	MaxRenew   int
	MaxPayload int
}
