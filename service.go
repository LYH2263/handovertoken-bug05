package handovertoken

import (
	"sync"
	"time"

	"github.com/LYH2263/go-handovertoken/internal/audit"
	"github.com/LYH2263/go-handovertoken/internal/clock"
	"github.com/LYH2263/go-handovertoken/internal/metrics"
	"github.com/LYH2263/go-handovertoken/internal/store"
)

// Service 是一次性移交令牌核心。
type Service struct {
	mu         sync.Mutex
	closed     bool
	opts       Options
	clock      clock.Clock
	policy     IssuePolicy
	tokens     *tokenRegistry
	watchers   *watchHub
	metrics    metrics.Counters
	audit      *audit.Logger
	disk       store.Store
	sweepEvery time.Duration
	nextID     uint64
}

// New 构造服务实例。
func New(opts Options, options ...Option) (*Service, error) {
	opts = opts.withDefaults()
	s := &Service{
		opts:       opts,
		clock:      clock.System{},
		policy:     opts.IssuePolicy,
		tokens:     newTokenRegistry(),
		watchers:   newWatchHub(),
		sweepEvery: opts.SweepEvery,
	}
	for _, opt := range options {
		opt(s)
	}
	if opts.AuditPath != "" {
		al, err := audit.Open(opts.AuditPath)
		if err != nil {
			return nil, err
		}
		s.audit = al
	}
	if opts.DataDir != "" {
		st, err := store.OpenDir(opts.DataDir)
		if err != nil {
			return nil, err
		}
		s.disk = st
	}
	return s, nil
}

func (s *Service) now() time.Time { return s.clock.Now() }

func (s *Service) auditLog(kind, ref string) {
	if s.audit != nil {
		_ = s.audit.Log(kind, ref)
	}
}

func (s *Service) nextTokenID() string {
	s.nextID++
	return formatID("tok", s.nextID)
}
