package session

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"slices"
)

var (
	ErrMessageTooLarge  = errors.New("the model cannot read this much at once")
	ErrUnexpectedResult = errors.New("no tool call is waiting for this result")
)

func (s *Session) Append(message Message) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	fitted, err := s.fit(message)
	if err != nil {
		return err
	}
	_, err = s.write(fitted.record())
	return err
}

func (s *Session) Configure(setup Setup) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.conversation.setup.isSame(setup) {
		return nil
	}
	_, err := s.write(record{Setup: &setup})
	return err
}

func (s Setup) isSame(other Setup) bool {
	mine, myError := json.Marshal(s, acceptBrokenText)
	theirs, theirError := json.Marshal(other, acceptBrokenText)
	return myError == nil && theirError == nil && bytes.Equal(mine, theirs)
}

func (s *Session) write(written record) (record, error) {
	line, err := written.encode()
	if err != nil {
		return {}, err
	}
	stored, err := decodeRecord(line)
	if err != nil {
		return {}, err
	}
	offset, err := s.log.append(line)
	if err != nil {
		return {}, err
	}
	s.conversation.addRecord(stored, position{File: s.name, Offset: offset}, position{File: s.name, Offset: offset + int64(len(line))})
	return stored, nil
}

func (s *Session) fit(message Message) (Message, error) {
	switch message := message.(type) {
	case UserMessage:
		return message, s.checkSize(message)
	case ToolResult:
		return s.fitResult(message)
	}
	return message, nil
}

func (s *Session) checkSize(message UserMessage) error {
	if messageTokens(message)+s.conversation.unreadUserTokens() > s.limits.unreadMessages() {
		return ErrMessageTooLarge
	}
	return nil
}

func (s *Session) fitResult(result ToolResult) (Message, error) {
	if !slices.Contains(s.conversation.unanswered, result.CallID) {
		return nil, ErrUnexpectedResult
	}
	left := max(0, s.limits.toolResults()-s.conversation.unreadTokens())
	waiting := len(s.conversation.unanswered)
	reserved := min(left/waiting, s.limits.smallestResult())
	return result.shortened(left-reserved*(waiting-1), reserved), nil
}
