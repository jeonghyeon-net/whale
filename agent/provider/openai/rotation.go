package openai

import (
	"cmp"
	"slices"
	"sync"
	"time"
)

const firstWaitGuess = time.Second

type rotation struct {
	mutex    sync.Mutex
	accounts []standing
}

type standing struct {
	waitGuess    time.Duration
	blockedUntil time.Time
}

func newRotation(accounts int) *rotation {
	return &rotation{accounts: make([]standing, accounts)}
}

func (r *rotation) order() []int {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	now := time.Now()
	order := make([]int, len(r.accounts))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Compare(r.accounts[a].remaining(now), r.accounts[b].remaining(now))
	})
	return order
}

func (s standing) remaining(now time.Time) time.Duration {
	return max(0, s.blockedUntil.Sub(now))
}

func (r *rotation) block(account int, wait time.Duration) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	now, blocked := time.Now(), &r.accounts[account]
	if wait <= 0 && now.Before(blocked.blockedUntil) {
		return
	}
	if wait <= 0 {
		blocked.waitGuess = max(firstWaitGuess, 2*blocked.waitGuess)
		wait = blocked.waitGuess
	}
	blocked.blockedUntil = now.Add(wait)
}

func (r *rotation) clear(account int) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.accounts[account] = {}
}

func (r *rotation) add() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.accounts = append(r.accounts, {})
}
