package handovertoken_test

import (
	"context"
	"errors"
	"testing"
	"time"

	handovertoken "github.com/LYH2263/go-handovertoken"
)

func TestBug05_SweepHonorsCancel(t *testing.T) {
	start := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
	svc, clk := newTestServiceClock(t, start)
	ctx := context.Background()
	const total = 20000
	for i := 0; i < total; i++ {
		if _, err := svc.Issue(ctx, handovertoken.IssueRequest{
			Subject: "sweep/many", Issuer: "i", Holder: "h", TTL: time.Millisecond,
		}); err != nil {
			t.Fatal(err)
		}
	}
	clk.Advance(2 * time.Millisecond)
	cancelCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	var sweepErr error
	var sweepN int
	go func() {
		sweepN, sweepErr = svc.SweepExpired(cancelCtx)
		close(done)
	}()
	time.Sleep(100 * time.Microsecond)
	cancel()
	<-done
	if sweepErr == nil && sweepN == total {
		t.Fatalf("completed all %d tokens without honoring cancel", sweepN)
	}
	if !errors.Is(sweepErr, context.Canceled) {
		t.Fatalf("want cancel, got %v (n=%d)", sweepErr, sweepN)
	}
	if sweepN >= total {
		t.Fatalf("swept all %d despite cancel", sweepN)
	}
}
