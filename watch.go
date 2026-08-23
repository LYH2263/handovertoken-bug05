package handovertoken

import (
	"sync"
	"sync/atomic"
)

type watchHub struct {
	mu       sync.Mutex
	nextID   uint64
	watchers map[uint64]*watcher
}

type watcher struct {
	id     uint64
	filter WatcherFilter
	ch     chan RevocationEvent
}

func newWatchHub() *watchHub {
	return &watchHub{watchers: make(map[uint64]*watcher)}
}

func (h *watchHub) Register(filter WatcherFilter, buf int) (uint64, <-chan RevocationEvent, func()) {
	if buf <= 0 {
		buf = 16
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	id := atomic.AddUint64(&h.nextID, 1)
	w := &watcher{id: id, filter: filter, ch: make(chan RevocationEvent, buf)}
	h.watchers[id] = w
	cancel := func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if cur, ok := h.watchers[id]; ok {
			close(cur.ch)
			delete(h.watchers, id)
		}
	}
	return id, w.ch, cancel
}

func (h *watchHub) closeAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, w := range h.watchers {
		close(w.ch)
		delete(h.watchers, id)
	}
}

func (h *watchHub) Count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.watchers)
}

func (h *watchHub) Dispatch(evt RevocationEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, w := range h.watchers {
		if !matchFilter(w.filter, evt) {
			continue
		}
		w.ch <- evt
	}
}

func matchFilter(f WatcherFilter, evt RevocationEvent) bool {
	if f.TokenID != "" && f.TokenID != evt.TokenID {
		return false
	}
	if f.SubjectPrefix != "" && !hasPrefix(evt.Subject, f.SubjectPrefix) {
		return false
	}
	return true
}

func hasPrefix(s, prefix string) bool {
	if prefix == "" {
		return true
	}
	if len(s) < len(prefix) {
		return false
	}
	return s[:len(prefix)] == prefix
}

// WatchRevocation 注册撤销事件监听。
func (s *Service) WatchRevocation(filter WatcherFilter, buf int) (uint64, <-chan RevocationEvent, func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.watchers.Register(filter, buf)
}
