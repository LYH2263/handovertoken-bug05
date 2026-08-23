package handovertoken

import "time"

type ticker struct {
	C <-chan time.Time
	t *time.Ticker
}

func newTicker(d time.Duration) *ticker {
	t := time.NewTicker(d)
	return &ticker{C: t.C, t: t}
}

func (tk *ticker) Stop() { tk.t.Stop() }
