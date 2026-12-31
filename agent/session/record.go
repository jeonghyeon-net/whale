package session

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"time"
	"unicode/utf8"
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
	_, line, err := r.encodeStored()
	return line, err
}

func (r record) encodeStored() (record, []byte, error) {
	r.Time = time.Now()
	if r.Setup != nil {
		canonical, err := canonicalSetup(*r.Setup)
		if err != nil {
			return record{}, nil, err
		}
		r.Setup = &canonical
	}
	line, err := json.Marshal(r, acceptBrokenText)
	if err != nil {
		return record{}, nil, err
	}
	r.normalizeDecoded()
	return r, append(line, '\n'), nil
}

// normalizeDecoded makes the in-memory record match what decodeRecord returns
// for the encoded line. JSON v2 encodes nil slices as empty arrays and empty
// byte slices as empty strings, so decoding turns nil into a non-nil empty
// slice (or drops empty omitempty/omitzero fields back to nil).
func (r *record) normalizeDecoded() {
	normalizeContent := func(content []Content) {
		if content == nil {
			return
		}
		for index := range content {
			file := &content[index].File
			if file.MediaType == "" && file.Data == nil {
				continue
			}
			if file.Data == nil {
				file.Data = []byte{}
			}
		}
	}
	if r.Summary != nil {
		r.Summary.UserMessages = nonNil(r.Summary.UserMessages)
	}
	if r.Setup != nil {
		r.Setup.Tools = nonNil(r.Setup.Tools)
		if canonical, err := canonicalSetup(*r.Setup); err == nil {
			r.Setup.Tools = canonical.Tools
		}
	}
	if r.User != nil {
		r.User.Content = nonNil(r.User.Content)
		normalizeContent(r.User.Content)
	}
	if r.Assistant != nil {
		if len(r.Assistant.ToolCalls) == 0 {
			r.Assistant.ToolCalls = nil
		}
		if len(r.Assistant.ProviderData) == 0 {
			r.Assistant.ProviderData = nil
		}
	}
	if r.ToolResult != nil {
		r.ToolResult.Content = nonNil(r.ToolResult.Content)
		normalizeContent(r.ToolResult.Content)
	}
}

func nonNil[T any](slice []T) []T {
	if slice == nil {
		return []T{}
	}
	return slice
}

func canonicalParameters(value jsontext.Value) (jsontext.Value, error) {
	if len(value) == 0 {
		return jsontext.Value("null"), nil
	}
	canonical := jsontext.Value(bytes.Clone(value))
	if err := canonical.Compact(acceptBrokenText); err != nil {
		return nil, err
	}
	return canonical, nil
}

// canonicalSetup returns a copy of s whose tool parameters are canonical JSON.
// It copies Tools before changing any parameter so caller-owned slices are
// never modified.
func canonicalSetup(s Setup) (Setup, error) {
	var tools []ToolDefinition
	for index, tool := range s.Tools {
		parameters, err := canonicalParameters(tool.Parameters)
		if err != nil {
			return Setup{}, err
		}
		if bytes.Equal(parameters, tool.Parameters) {
			continue
		}
		if tools == nil {
			tools = make([]ToolDefinition, len(s.Tools))
			copy(tools, s.Tools)
		}
		tools[index].Parameters = parameters
	}
	if tools != nil {
		s.Tools = tools
	}
	return s, nil
}

func decodeRecord(line []byte) (record, error) {
	var decoded record
	err := json.Unmarshal(line, &decoded, acceptBrokenText)
	return decoded, err
}

func (r record) hasBrokenText() bool {
	brokenString := func(s string) bool { return !utf8.ValidString(s) }
	brokenBytes := func(b []byte) bool { return !utf8.Valid(b) }
	brokenContent := func(content []Content) bool {
		for _, one := range content {
			if brokenString(one.Text) || brokenString(string(one.File.MediaType)) {
				return true
			}
		}
		return false
	}
	if r.Summary != nil {
		if brokenString(r.Summary.Text) {
			return true
		}
		for _, message := range r.Summary.UserMessages {
			if brokenString(message) {
				return true
			}
		}
	}
	if r.Setup != nil {
		if brokenString(r.Setup.System) {
			return true
		}
		for _, tool := range r.Setup.Tools {
			if brokenString(string(tool.Name)) || brokenString(tool.Description) || brokenBytes(tool.Parameters) {
				return true
			}
		}
	}
	if r.User != nil && brokenContent(r.User.Content) {
		return true
	}
	if r.Assistant != nil {
		if brokenString(string(r.Assistant.Model)) || brokenString(r.Assistant.Text) || brokenString(r.Assistant.Reasoning) || brokenBytes(r.Assistant.ProviderData) {
			return true
		}
		for _, call := range r.Assistant.ToolCalls {
			if brokenString(string(call.ID)) || brokenString(string(call.Name)) || brokenString(string(call.Arguments)) {
				return true
			}
		}
	}
	if r.ToolResult != nil && (brokenString(string(r.ToolResult.CallID)) || brokenContent(r.ToolResult.Content)) {
		return true
	}
	return false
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
