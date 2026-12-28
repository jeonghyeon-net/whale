package web_search

import (
	"cmp"
	"slices"
	"sync"
	"time"
)

type refusals struct {
	mutex sync.Mutex
	guess time.Duration
	until time.Time
}

func (r *refusals) add(serverWait time.Duration) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	now := time.Now()
	wait := serverWait
	if wait <= 0 {
		if !now.Before(r.until) {
			r.guess = max(2*r.guess, time.Second)
		}
		wait = r.guess
	}
	if until := now.Add(wait); until.After(r.until) {
		r.until = until
	}
}

func (r *refusals) clear() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.guess, r.until = 0, time.Time{}
}

func (r *refusals) clearIfIdle() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if !time.Now().Before(r.until) {
		r.guess, r.until = 0, time.Time{}
	}
}

func (r *refusals) remaining() time.Duration {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return max(time.Until(r.until), 0)
}

func inOrder(services []*Service) []*Service {
	waits := map[*Service]time.Duration{}
	for _, service := range services {
		waits[service] = service.refusals.remaining()
	}
	return slices.SortedStableFunc(slices.Values(services), func(a, b *Service) int {
		return cmp.Compare(waits[a], waits[b])
	})
}
