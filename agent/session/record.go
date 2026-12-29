package session

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"time"
)

type record struct {
	Summary    *summary          `json:"summary,omitzero"`
	Start      *start            `json:"start,omitzero"`
	Setup      *Setup            `json:"setup,omitzero"`
	User       *UserMessage      `json:"user,omitzero"`
	Assistant  *AssistantMessage `json:"assistant,omitzero"`
	ToolResult *ToolResult       `json:"tool_result,omitzero"`
	Time       time.Time         `json:"time"`
}

type start struct {
	Directory      string    `json:"directory"`
	Parent         fileName  `json:"parent,omitzero"`
	InheritedUntil int64     `json:"inherited_until,omitzero"`
	Kind           childKind `json:"kind,omitzero"`
}

type childKind string

const (
	subagentLog childKind = "subagent"
	userFork    childKind = "fork"
)

type summary struct {
	Text            string   `json:"text"`
	UserMessages    []string `json:"user_messages"`
	CoveredUntil    position `json:"covered_until"`
	PreviousSummary position `json:"previous_summary,omitzero"`
	Setup           position `json:"setup"`
}

type fileName string

type position struct {
	File   fileName `json:"file"`
	Offset int64    `json:"offset"`
}

var acceptBrokenText = json.JoinOptions(jsontext.AllowInvalidUTF8(true), jsontext.AllowDuplicateNames(true))

func (r record) encode() ([]byte, error) {
	r.Time = time.Now()
	line, err := json.Marshal(r, acceptBrokenText)
	return append(line, '\n'), err
}

func decodeRecord(line []byte) (record, error) {
	var decoded record
	err := json.Unmarshal(line, &decoded, acceptBrokenText)
	return decoded, err
}

func (r record) message() Message {
	switch {
	case r.User != nil:
		return *r.User
	case r.Assistant != nil:
		return *r.Assistant
	case r.ToolResult != nil:
		return *r.ToolResult
	}
	return nil
}
