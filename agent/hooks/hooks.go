// Package hooks runs trusted, user-configured commands at agent boundaries.
package hooks

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"sync/atomic"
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
	SessionEnd         Event = "SessionEnd"
	SubagentStart      Event = "SubagentStart"
	SubagentStop       Event = "SubagentStop"
	StopFailure        Event = "StopFailure"
	PreCompact         Event = "PreCompact"
	PostCompact        Event = "PostCompact"
	Notification       Event = "Notification"
)

type rule struct {
	Event   Event  `json:"event"`
	Matcher string `json:"matcher"`
	Command string `json:"command"`
	Timeout int    `json:"timeout_seconds"`
	Async   bool   `json:"async"`
	JSON    bool   `json:"json"`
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
	Reason    string         `json:"reason,omitzero"`
	Truncated bool           `json:"truncated,omitzero"`
}

// Runner is shared by all agents in a team. Only matching events take a slot.
type Runner struct {
	cwd        string
	displayCWD string
	rules      atomic.Pointer[map[Event][]rule]
	slots      chan struct{}
	async      background
	warning    func(error)
}

func newRunner(cwd string) *Runner {
	return &Runner{cwd: cwd, slots: make(chan struct{}, 4)}
}

// Published tables are immutable. In-flight events keep their original snapshot.
func (r *Runner) replace(rules map[Event][]rule) { r.rules.Store(&rules) }

func (r *Runner) lookup(event Event) []rule {
	if r != nil {
		if rules := r.rules.Load(); rules != nil {
			return (*rules)[event]
		}
	}
	return nil
}

func parse(src io.Reader, cwd string) (*Runner, error) {
	rules, err := parseRules(src)
	if err != nil || len(rules) == 0 {
		return nil, err
	}
	table := make(map[Event][]rule)
	for _, h := range rules {
		table[h.Event] = append(table[h.Event], h)
	}
	r := newRunner(cwd)
	r.replace(table)
	return r, nil
}

const maxConfigBytes = 256 << 10

func parseRules(src io.Reader) ([]rule, error) {
	const limit = maxConfigBytes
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
	for i := range rules {
		if err := rules[i].prepare(); err != nil {
			return nil, fmt.Errorf("hook %d: %w", i+1, err)
		}
	}
	return rules, nil
}

func (e Event) gate() bool { return e == SessionStart || e == UserPromptSubmit || e == PreToolUse }

func (h *rule) prepare() error {
	switch h.Event {
	case SessionStart, UserPromptSubmit, Stop, SessionEnd, SubagentStart, SubagentStop, StopFailure, PreCompact, PostCompact, Notification:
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
	if h.Async && (h.JSON || h.Event.gate()) {
		return errors.New("async hooks must be observers without JSON responses")
	}
	if h.JSON && !h.Event.gate() && h.Event != PostToolUse && h.Event != PostToolUseFailure {
		return errors.New("this event does not support JSON responses")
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

func (r *Runner) Has(event Event) bool { return len(r.lookup(event)) != 0 }

func (r *Runner) Run(ctx context.Context, p Payload) error {
	_, err := r.Apply(ctx, p)
	return err
}

func (r *Runner) Apply(ctx context.Context, p Payload) (Result, error) {
	rules := r.lookup(p.Event)
	for i, h := range rules {
		if h.pattern != nil && !h.pattern.MatchString(p.Tool) {
			continue
		}
		return r.dispatch(ctx, p, rules[i:])
	}
	return Result{}, nil
}

func (r *Runner) dispatch(ctx context.Context, p Payload, rules []rule) (Result, error) {
	if len(p.Prompt)+len(p.Input) > 1<<20 {
		return Result{}, fmt.Errorf("%s hook input exceeds 1 MiB", p.Event)
	}
	p.CWD = cmp.Or(r.displayCWD, r.cwd)
	// Never truncate decision inputs. Bound large text returned by tools instead.
	for _, value := range []*string{&p.Result, &p.Failure, &p.Answer, &p.Reason} {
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
	var result Result
	var data []byte
	var syncSlot bool
	var extra strings.Builder
	for i, h := range rules {
		if i > 0 && h.pattern != nil && !h.pattern.MatchString(p.Tool) {
			continue
		}
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		if h.Async {
			if !r.reserve() {
				continue
			}
		} else if !syncSlot {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, time.Minute)
			defer cancel()
			select {
			case r.slots <- struct{}{}:
				defer func() { <-r.slots }()
			case <-ctx.Done():
				return Result{}, ctx.Err()
			}
			syncSlot = true
		}
		if data == nil {
			var err error
			data, err = json.Marshal(p)
			if err != nil {
				if h.Async {
					r.release()
				}
				return Result{}, fmt.Errorf("%s hook input: %w", p.Event, err)
			}
		}
		if h.Async {
			go r.runAsync(h, data)
			continue
		}
		response, err := h.run(ctx, r.cwd, data)
		if err != nil {
			return Result{}, fmt.Errorf("%s hook: %w", p.Event, err)
		}
		if response.UpdatedInput != nil {
			result.UpdatedInput = response.UpdatedInput
			p.Input = response.UpdatedInput
			data = nil
		}
		if response.AdditionalContext != "" {
			if extra.Len() > 0 {
				extra.WriteByte('\n')
			}
			if extra.Len()+len(response.AdditionalContext) > 16<<10 {
				return Result{}, fmt.Errorf("%s hook context exceeds 16 KiB", p.Event)
			}
			extra.WriteString(response.AdditionalContext)
		}
	}
	result.AdditionalContext = extra.String()
	return result, nil
}
