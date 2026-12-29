package web_search

import (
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
	isNew := !time.Now().Before(r.until)
	if serverWait == 0 && isNew {
		r.guess = max(2*r.guess, time.Second)
	}
	if serverWait == 0 {
		serverWait = r.guess
	}
	r.mutex.Unlock()
	r.rest(serverWait)
}

func (r *refusals) rest(wait time.Duration) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if until := time.Now().Add(wait); until.After(r.until) {
		r.until = until
	}
}

func (r *refusals) clear() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.guess = 0
}

func (r *refusals) remaining() time.Duration {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return max(time.Until(r.until), 0)
}

func (s *Service) isResting() bool { return s.refusals.remaining() > 0 }
