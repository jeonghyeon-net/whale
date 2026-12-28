package session

import (
	"errors"
	"reflect"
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
	if reflect.DeepEqual(s.conversation.setup, setup) {
		return nil
	}
	_, err := s.write(record{Setup: &setup})
	return err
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
	if messageTokens(message)+s.conversation.unreadTokens() > s.limits.unreadMessages() {
		return ErrMessageTooLarge
	}
	return nil
}

func (s *Session) fitResult(result ToolResult) (Message, error) {
	if !slices.Contains(s.conversation.unanswered, result.CallID) {
		return nil, ErrUnexpectedResult
	}
	return result.shortened(s.limits.toolResults()-s.conversation.unreadTokens(), s.limits.smallestResult()), nil
}
