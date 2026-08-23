package handovertoken

import (
	"sort"
	"time"
)

type tokenRegistry struct {
	byID      map[string]*tokenRecord
	bySubject map[string][]string
}

func newTokenRegistry() *tokenRegistry {
	return &tokenRegistry{
		byID:      make(map[string]*tokenRecord),
		bySubject: make(map[string][]string),
	}
}

func (r *tokenRegistry) Put(rec *tokenRecord) {
	id := rec.token.ID
	r.byID[id] = rec
	subj := rec.token.Subject
	r.bySubject[subj] = append(r.bySubject[subj], id)
}

func (r *tokenRegistry) Get(id string) (*tokenRecord, bool) {
	rec, ok := r.byID[id]
	return rec, ok
}

func (r *tokenRegistry) Delete(id string) {
	rec, ok := r.byID[id]
	if !ok {
		return
	}
	delete(r.byID, id)
	ids := r.bySubject[rec.token.Subject]
	kept := make([]string, 0, len(ids))
	for _, x := range ids {
		if x != id {
			kept = append(kept, x)
		}
	}
	r.bySubject[rec.token.Subject] = kept
}

func (r *tokenRegistry) ActiveCount(now time.Time) int {
	n := 0
	for _, rec := range r.byID {
		st := rec.token.State
		if st != StateIssued && st != StateLeased {
			continue
		}
		if rec.expired(now) {
			continue
		}
		n++
	}
	return n
}

func (r *tokenRegistry) ExportSubjectOrder(subject string) []string {
	ids := r.bySubject[subject]
	out := make([]string, len(ids))
	copy(out, ids)
	return out
}

func (r *tokenRegistry) ListBySubject(subject string) []Token {
	ids := r.bySubject[subject]
	out := make([]Token, 0, len(ids))
	for _, id := range ids {
		if rec, ok := r.byID[id]; ok {
			out = append(out, rec.view())
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].IssuedAt.Before(out[j].IssuedAt) })
	return out
}

func (r *tokenRegistry) ListActive(now time.Time) []Token {
	out := make([]Token, 0)
	for _, rec := range r.byID {
		st := rec.token.State
		if st != StateIssued && st != StateLeased {
			continue
		}
		if rec.expired(now) {
			continue
		}
		out = append(out, rec.view())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].IssuedAt.Before(out[j].IssuedAt) })
	return out
}

func (r *tokenRegistry) All() []Token {
	out := make([]Token, 0, len(r.byID))
	for _, rec := range r.byID {
		out = append(out, rec.view())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].IssuedAt.Before(out[j].IssuedAt) })
	return out
}
