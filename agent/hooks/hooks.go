// Package hooks runs trusted, user-configured commands at agent boundaries.
package hooks

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type Event string

const (
	SessionStart       Event = "SessionStart"
	UserPromptSubmit   Event = "UserPromptSubmit"
	PreToolUse         Event = "PreToolUse"
	PostToolUse        Event = "PostToolUse"
	PostToolUseFailure Event = "PostToolUseFailure"
	Stop               Event = "Stop"
)

type rule struct {
	Event   Event  `json:"event"`
	Matcher string `json:"matcher"`
	Command string `json:"command"`
	Timeout int    `json:"timeout_seconds"`
	pattern *regexp.Regexp
}

type Payload struct {
	Event     Event          `json:"hook_event_name"`
	CWD       string         `json:"cwd"`
	Session   string         `json:"session_id"`
	Agent     string         `json:"agent"`
	Prompt    string         `json:"prompt,omitzero"`
	Tool      string         `json:"tool_name,omitzero"`
	ID        string         `json:"tool_use_id,omitzero"`
	Input     jsontext.Value `json:"tool_input,omitzero"`
	Result    string         `json:"tool_response,omitzero"`
	Failure   string         `json:"error,omitzero"`
	Answer    string         `json:"last_assistant_message,omitzero"`
	Truncated bool           `json:"truncated,omitzero"`
}

// Runner is shared by all agents in a team. Only matching events take a slot.
type Runner struct {
	cwd   string
	rules map[Event][]rule
	slots chan struct{}
}

func Load(home, cwd string) (*Runner, error) {
	if home == "" || os.Getenv("WHALE_HOOK_ACTIVE") == "1" {
		return nil, nil
	}
	path := filepath.Join(home, ".whale", "hooks.json")
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	r, err := parse(file, cwd)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return r, nil
}

func parse(src io.Reader, cwd string) (*Runner, error) {
	const limit = 256 << 10
	data, err := io.ReadAll(io.LimitReader(src, limit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, errors.New("configuration exceeds 256 KiB")
	}
	var rules []rule
	if err := json.Unmarshal(data, &rules, json.RejectUnknownMembers(true)); err != nil {
		return nil, err
	}
	if rules == nil || len(rules) > 64 {
		return nil, errors.New("expected an array of at most 64 hooks")
	}
	if len(rules) == 0 {
		return nil, nil
	}
	r := &Runner{cwd: cwd, rules: make(map[Event][]rule), slots: make(chan struct{}, 4)}
	for i, h := range rules {
		if err := h.prepare(); err != nil {
			return nil, fmt.Errorf("hook %d: %w", i+1, err)
		}
		r.rules[h.Event] = append(r.rules[h.Event], h)
	}
	return r, nil
}

func (h *rule) prepare() error {
	switch h.Event {
	case SessionStart, UserPromptSubmit, Stop:
		if h.Matcher != "" {
			return errors.New("matcher requires a tool event")
		}
	case PreToolUse, PostToolUse, PostToolUseFailure:
		if h.Matcher != "" {
			pattern, err := regexp.Compile(`\A(?:` + h.Matcher + `)\z`)
			if err != nil {
				return err
			}
			h.pattern = pattern
		}
	default:
		return fmt.Errorf("unknown event %q", h.Event)
	}
	if strings.TrimSpace(h.Command) == "" || strings.ContainsRune(h.Command, 0) {
		return errors.New("invalid command")
	}
	if h.Timeout == 0 {
		h.Timeout = 5
	}
	if h.Timeout < 1 || h.Timeout > 60 {
		return errors.New("timeout_seconds must be between 1 and 60")
	}
	return nil
}

func (r *Runner) Has(event Event) bool { return r != nil && len(r.rules[event]) != 0 }

func (r *Runner) Run(ctx context.Context, p Payload) error {
	if r == nil {
		return nil
	}
	rules := r.rules[p.Event]
	for i, h := range rules {
		if h.pattern != nil && !h.pattern.MatchString(p.Tool) {
			continue
		}
		return r.dispatch(ctx, p, rules[i:])
	}
	return nil
}

func (r *Runner) dispatch(ctx context.Context, p Payload, rules []rule) error {
	select {
	case r.slots <- struct{}{}:
		defer func() { <-r.slots }()
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	p.CWD = r.cwd
	// Never truncate decision inputs. Bound large text returned by tools instead.
	for _, value := range []*string{&p.Result, &p.Failure, &p.Answer} {
		const limit = 64 << 10
		if len(*value) > limit {
			end := limit
			for end > 0 && !utf8.RuneStart((*value)[end]) {
				end--
			}
			*value = (*value)[:end]
			p.Truncated = true
		}
	}
	data, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("%s hook input: %w", p.Event, err)
	}
	for i, h := range rules {
		if i > 0 && h.pattern != nil && !h.pattern.MatchString(p.Tool) {
			continue
		}
		child, cancel := context.WithTimeout(ctx, time.Duration(h.Timeout)*time.Second)
		err := execute(child, r.cwd, h.Command, data)
		cancel()
		if err != nil {
			return fmt.Errorf("%s hook: %w", p.Event, err)
		}
	}
	return nil
}
