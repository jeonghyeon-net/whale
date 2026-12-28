package session

import "errors"

type limits struct {
	usableTokens int
}

func newLimits(options Options) (limits, error) {
	usable := options.ContextTokens - options.OutputTokens
	if usable <= 0 || options.OutputTokens <= 0 {
		return {}, errors.New("ContextTokens must be larger than OutputTokens, and both must be positive")
	}
	return {usableTokens: usable}, nil
}

func (l limits) startSummary() int   { return l.usableTokens / 2 }
func (l limits) mustSummarize() int  { return l.usableTokens * 9 / 10 }
func (l limits) mergeSummaries() int { return l.usableTokens / 4 }
func (l limits) recentMessages() int { return l.usableTokens / 10 }
func (l limits) summary() int        { return l.usableTokens / 5 }
func (l limits) userMessages() int   { return l.usableTokens / 20 }
func (l limits) toolResults() int    { return l.usableTokens / 4 }
func (l limits) smallestResult() int { return l.usableTokens / 200 }
func (l limits) unreadMessages() int { return l.usableTokens / 2 }
