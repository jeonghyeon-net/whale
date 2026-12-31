package session

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"slices"
	"unicode/utf8"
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
	return s.configureLocked(setup)
}

func (s *Session) configureLocked(setup Setup) error {
	if s.conversation.setup.isSame(setup) {
		return nil
	}
	_, err := s.write(record{Setup: &setup})
	return err
}

func (s Setup) isSame(other Setup) bool {
	if !s.hasBrokenText() && !other.hasBrokenText() {
		if s.System != other.System || len(s.Tools) != len(other.Tools) {
			return false
		}
		for index, tool := range s.Tools {
			otherTool := other.Tools[index]
			if tool.Name != otherTool.Name || tool.Description != otherTool.Description ||
				!sameParameters(tool.Parameters, otherTool.Parameters) {
				return false
			}
		}
		return true
	}
	mineSetup, myError := canonicalSetup(s)
	if myError != nil {
		return false
	}
	theirSetup, theirError := canonicalSetup(other)
	if theirError != nil {
		return false
	}
	mine, myError := json.Marshal(mineSetup, acceptBrokenText)
	theirs, theirError := json.Marshal(theirSetup, acceptBrokenText)
	return myError == nil && theirError == nil && bytes.Equal(mine, theirs)
}

func (s Setup) hasBrokenText() bool {
	if !utf8.ValidString(s.System) {
		return true
	}
	for _, tool := range s.Tools {
		if !utf8.ValidString(string(tool.Name)) || !utf8.ValidString(tool.Description) || !utf8.Valid(tool.Parameters) {
			return true
		}
	}
	return false
}

func sameParameters(mine, theirs jsontext.Value) bool {
	mineCanonical, myError := canonicalParameters(mine)
	if myError != nil {
		return false
	}
	theirCanonical, theirError := canonicalParameters(theirs)
	if theirError != nil {
		return false
	}
	return bytes.Equal(mineCanonical, theirCanonical)
}

func (s *Session) write(written record) (record, error) {
	stored, line, err := written.encodeStored()
	if err != nil {
		return {}, err
	}
	if stored.hasBrokenText() {
		stored, err = decodeRecord(line)
		if err != nil {
			return {}, err
		}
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
