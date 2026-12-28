package opencode

import (
	"cmp"
	"slices"
	"sync"
	"time"
)

type rotation struct {
	mutex        sync.Mutex
	blockedUntil []time.Time
}

func newRotation(accounts int) *rotation {
	return &rotation{blockedUntil: make([]time.Time, accounts)}
}

func (r *rotation) order() []int {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	now := time.Now()
	order := make([]int, len(r.blockedUntil))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Compare(r.remaining(a, now), r.remaining(b, now))
	})
	return order
}

func (r *rotation) block(account int, duration time.Duration) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.blockedUntil[account] = time.Now().Add(duration)
}

func (r *rotation) remaining(account int, now time.Time) time.Duration {
	return max(0, r.blockedUntil[account].Sub(now))
}
