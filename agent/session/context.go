package session

import (
	"cmp"
	"context"
	"errors"
	"path/filepath"
)

var ErrContextFull = errors.New("nothing is left to summarize, but the conversation does not fit the model")

type Context struct {
	Setup    Setup
	Messages []Message
}

func (s *Session) Context(ctx context.Context) (Context, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if err := s.interruptUnanswered(); err != nil {
		return {}, err
	}
	if err := s.makeRoom(ctx); err != nil {
		return {}, err
	}
	return s.contextUntil(len(s.conversation.entries)), nil
}

func (s *Session) Compact(ctx context.Context) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	failures := s.failures
	if err := cmp.Or(s.interruptUnanswered(), s.waitForSummary(ctx)); err != nil {
		return err
	}
	if s.failures > failures {
		return errors.New("the model could not write a summary")
	}
	return nil
}

func (s *Session) ReportOverflow() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.isOverflowed = true
}

func (s *Session) interruptUnanswered() error {
	var err error
	for err == nil && len(s.conversation.unanswered) > 0 {
		_, err = s.write(interruptedResult(s.conversation.unanswered[0]).record())
	}
	return err
}

func (s *Session) makeRoom(ctx context.Context) error {
	err := s.applyFinishedSummary()
	for err == nil && s.isFull() {
		err = s.waitForSummary(ctx)
	}
	if err != nil {
		return err
	}
	if s.conversation.tokens() >= s.limits.startSummary() && s.failures < maxEarlyFailures {
		s.startSummary()
	}
	return nil
}

func (s *Session) isFull() bool {
	return s.isOverflowed || s.conversation.tokens() >= s.limits.mustSummarize()
}

func (s *Session) contextUntil(end int) Context {
	messages := make([]Message, 0, len(s.conversation.summaries)+end)
	for _, one := range s.conversation.summaries {
		messages = append(messages, userText(one.summary.render(filepath.Join(s.folder, string(one.at.File)))))
	}
	for _, one := range s.conversation.entries[:end] {
		messages = append(messages, one.message)
	}
	return {Setup: s.conversation.setup, Messages: messages}
}

func userText(text string) UserMessage {
	return {Content: []Content{{Text: text}}}
}
