package session

import (
	"errors"
	"slices"
	"uuid"
)

func (s *Session) Spawn(setup Setup, options Options) (*Session, error) {
	first := start{Directory: s.directory, Parent: s.name, Kind: subagentLog}
	return create(s.folder, newChildName(), options, record{Start: &first}, record{Setup: &setup})
}

func (s *Session) Fork(options Options) (*Session, error) { return s.fork(subagentLog, options) }

func (s *Session) ForkForUser(options Options) (*Session, error) {
	title := s.Title()
	if title != "" {
		if _, err := normalizeTitle(title); err != nil {
			return nil, err
		}
	}
	forked, err := s.fork(userFork, options)
	if err != nil {
		return nil, err
	}
	if title != "" {
		if err := forked.SetTitle(title); err != nil {
			path := forked.Path()
			return nil, errors.Join(err, forked.Close(), removeIfExists(path))
		}
	}
	return forked, nil
}

func (s *Session) fork(kind childKind, options Options) (*Session, error) {
	history, end, err := s.finishedSteps()
	if err != nil {
		return nil, err
	}
	if err := s.log.waitUntilSaved(); err != nil {
		return nil, err
	}
	first := start{Directory: s.directory, Parent: s.name, InheritedUntil: end, Kind: kind}
	child, err := createLogWith(s.folder, newChildName(), record{Start: &first})
	if err != nil {
		return nil, err
	}
	opened, err := newSession(child, s.directory, history, options)
	if err != nil {
		return nil, errors.Join(err, removeIfExists(child.file.Name()))
	}
	return opened, nil
}

func newChildName() fileName {
	return fileName(uuid.NewV7().String() + fileExtension)
}

func (s *Session) finishedSteps() (history *conversation, end int64, err error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if len(s.conversation.unanswered) == 0 {
		return s.conversation.until(len(s.conversation.entries)), s.log.size, nil
	}
	unfinished := s.conversation.lastAssistant()
	end = s.conversation.entries[unfinished].start.Offset
	if s.conversation.setupAt.File == s.name && s.conversation.setupAt.Offset > end {
		history, err = load(s.folder, s.name, end)
		return history, end, err
	}
	return s.conversation.until(unfinished), end, nil
}

func (c *conversation) until(end int) *conversation {
	copied := &conversation{
		setup:     c.setup,
		setupAt:   c.setupAt,
		summaries: slices.Clone(c.summaries),
		entries:   slices.Clone(c.entries[:end]),
	}
	if c.reportedEntries <= end {
		copied.reportedTokens, copied.reportedEntries = c.reportedTokens, c.reportedEntries
	}
	return copied
}
