package session

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"time"
)

const (
	maxEarlyFailures   = 3
	maxSummaryFailures = 6
	summaryRetryDelay  = 2 * time.Second
)

type Summarize func(ctx context.Context, request SummaryRequest) (string, error)

type modelFailure interface {
	error
	Retryable() bool
	ContextTooLong() bool
}

type SummaryRequest struct {
	Context   Context
	MaxTokens int
}

type summaryWork struct {
	done    chan struct{}
	cancel  context.CancelFunc
	split   int
	isMerge bool
	text    string
	err     error
}

func (s *Session) startSummary() (started bool) {
	s.pruneWorks()
	if s.work != nil {
		return true
	}
	split := s.conversation.splitForSummary(s.limits.recentMessages())
	if split == 0 && len(s.conversation.summaries) < 2 {
		return false
	}
	isMerge := split == 0 || s.conversation.summaryTokens() >= s.limits.mergeSummaries()
	background, cancel := context.WithCancel(s.background)
	s.work = &summaryWork{done: make(chan struct{}), cancel: cancel, split: split, isMerge: isMerge}
	if s.failures >= maxSummaryFailures {
		s.work.text = s.conversation.excerpt(split, isMerge, s.limits.summary())
		cancel()
		close(s.work.done)
		return true
	}
	request := SummaryRequest{Context: s.contextUntil(split), MaxTokens: s.limits.summary()}
	request.Context.Messages = append(request.Context.Messages, userText(summaryInstruction(isMerge)))
	if s.works == nil {
		s.works = map[*summaryWork]struct{}{}
	}
	s.works[s.work] = struct{}{}
	go s.work.run(background, s.options.Summarize, request, time.Duration(s.failures)*summaryRetryDelay)
	return true
}

func (w *summaryWork) run(ctx context.Context, summarize Summarize, request SummaryRequest, delay time.Duration) {
	defer close(w.done)
	defer w.cancel()
	timer := time.NewTimer(delay)
	defer func() {
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
	}()
	select {
	case <-ctx.Done():
		w.err = ctx.Err()
	case <-timer.C:
		w.text, w.err = summarize(ctx, request)
	}
	if w.err == nil && strings.TrimSpace(w.text) == "" {
		w.err = errors.New("the model returned an empty summary")
	}
}

func (s *Session) waitForSummary(ctx context.Context) error {
	if !s.startSummary() {
		s.isOverflowed = false
		return ErrContextFull
	}
	work := s.work
	if err := s.waitUnlocked(ctx, work.done); err != nil {
		return err
	}
	err := cmp.Or(s.applyFinishedSummary(), hopeless(work.err))
	if err != nil {
		s.failures = 0
	}
	return err
}

func hopeless(err error) error {
	failure, isFailure := errors.AsType[modelFailure](err)
	if !isFailure || failure.Retryable() || failure.ContextTooLong() {
		return nil
	}
	return err
}

func (s *Session) waitUnlocked(ctx context.Context, done <-chan struct{}) error {
	s.mutex.Unlock()
	defer s.mutex.Lock()
	select {
	case <-done:
		return s.background.Err()
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Session) applyFinishedSummary() error {
	if s.work == nil || !s.work.isDone() {
		return nil
	}
	work := s.work
	s.work = nil
	delete(s.works, work)
	if work.err != nil {
		s.countFailure(work.err)
		return nil
	}
	written, err := s.write(record{Summary: s.newSummary(work)})
	if err != nil {
		return err
	}
	s.failures, s.isOverflowed = 0, false
	s.conversation.applySummary(*written.Summary, work)
	return nil
}

func (s *Session) pruneWorks() {
	for work := range s.works {
		if work.isDone() {
			delete(s.works, work)
		}
	}
}

func (s *Session) countFailure(err error) {
	if hopeless(err) == nil {
		s.failures++
		return
	}
	s.failures = min(s.failures+1, maxEarlyFailures)
}

func (w *summaryWork) isDone() bool {
	select {
	case <-w.done:
		return true
	default:
		return false
	}
}

func (s *Session) newSummary(work *summaryWork) *summary {
	created := s.conversation.summaryPosition(work)
	created.Text = cutMiddle(work.text, s.limits.summary())
	created.UserMessages = s.conversation.userMessages(work, s.limits.userMessages())
	return &created
}

func (c *conversation) summaryPosition(work *summaryWork) summary {
	created := summary{Setup: c.setupAt}
	if len(c.summaries) > 0 {
		created.CoveredUntil = c.summaries[len(c.summaries)-1].summary.CoveredUntil
	}
	if work.split > 0 {
		created.CoveredUntil = c.entries[work.split-1].end
	}
	if !work.isMerge && len(c.summaries) > 0 {
		created.PreviousSummary = c.summaries[len(c.summaries)-1].at
	}
	return created
}

func (c *conversation) applySummary(written summary, work *summaryWork) {
	if work.isMerge {
		c.summaries = nil
	}
	c.summaries = append(c.summaries, placedSummary{summary: written, at: c.lastRecordAt})
	c.entries = slices.Clone(c.entries[work.split:])
	c.forgetReport()
}
