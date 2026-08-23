package handovertoken_test

import (
	"context"
	"sync"
	"testing"
	"time"

	handovertoken "github.com/LYH2263/go-handovertoken"
)

type stepClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *stepClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *stepClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func newTestService(t *testing.T) *handovertoken.Service {
	t.Helper()
	svc, err := handovertoken.New(handovertoken.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	return svc
}

func newTestServiceClock(t *testing.T, start time.Time) (*handovertoken.Service, *stepClock) {
	t.Helper()
	sc := &stepClock{t: start}
	svc, err := handovertoken.New(handovertoken.Options{}, handovertoken.WithClock(sc))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	return svc, sc
}

func issueToken(t *testing.T, svc *handovertoken.Service, subject string) (*handovertoken.IssueResult, error) {
	t.Helper()
	return svc.Issue(context.Background(), handovertoken.IssueRequest{
		Subject: subject,
		Issuer:  "issuer",
		Holder:  "holder",
		TTL:     time.Minute,
	})
}
