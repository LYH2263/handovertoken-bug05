package handovertoken

import (
	"time"

	"github.com/LYH2263/go-handovertoken/internal/clock"
)

type Option func(*Service)

func WithClock(c clock.Clock) Option {
	return func(s *Service) { s.clock = c }
}

type Options struct {
	Namespace   string
	DataDir     string
	AuditPath   string
	SweepEvery  time.Duration
	IssuePolicy IssuePolicy
}

func (o Options) withDefaults() Options {
	if o.Namespace == "" {
		o.Namespace = "default"
	}
	if o.SweepEvery <= 0 {
		o.SweepEvery = 5 * time.Second
	}
	if o.IssuePolicy.DefaultTTL <= 0 {
		o.IssuePolicy.DefaultTTL = 5 * time.Minute
	}
	if o.IssuePolicy.MaxTTL <= 0 {
		o.IssuePolicy.MaxTTL = 24 * time.Hour
	}
	if o.IssuePolicy.MaxRenew <= 0 {
		o.IssuePolicy.MaxRenew = 8
	}
	if o.IssuePolicy.MaxPayload <= 0 {
		o.IssuePolicy.MaxPayload = 64 * 1024
	}
	return o
}

func DefaultIssuePolicy() IssuePolicy {
	return IssuePolicy{
		DefaultTTL: 5 * time.Minute,
		MaxTTL:     24 * time.Hour,
		MaxRenew:   8,
		MaxPayload: 64 * 1024,
	}
}
