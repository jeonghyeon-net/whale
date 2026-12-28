package opencode

import (
	"sync"
	"time"
)

const firstWaitGuess = time.Second

type waitGuesses struct {
	mutex   sync.Mutex
	guesses []waitGuess
}

type waitGuess struct {
	length time.Duration
	until  time.Time
}

func newWaitGuesses(accounts int) *waitGuesses {
	return &waitGuesses{guesses: make([]waitGuess, accounts)}
}

func (g *waitGuesses) next(account int) time.Duration {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	guess := &g.guesses[account]
	if time.Now().Before(guess.until) {
		return time.Until(guess.until)
	}
	guess.length = max(firstWaitGuess, 2*guess.length)
	guess.until = time.Now().Add(guess.length)
	return guess.length
}

func (g *waitGuesses) forget(account int) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.guesses[account] = {}
}
