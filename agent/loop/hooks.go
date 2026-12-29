package loop

import (
	"context"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/hooks"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func (a *Agent) apply(ctx context.Context, r *hooks.Runner, p hooks.Payload) (hooks.Result, error) {
	p.Agent = a.options.AgentName
	p.Session = string(a.options.SessionID)
	return r.Apply(ctx, p)
}

// Observe emits a hook outside of agent locks. Failures never roll back a
// completed operation or change the model's tool success/error signal.
func (a *Agent) Observe(ctx context.Context, p hooks.Payload) string {
	if a == nil || a.options.Hooks == nil || ctx.Err() != nil {
		return ""
	}
	r, err := a.options.Hooks.Current()
	var result hooks.Result
	if err == nil {
		result, err = a.apply(ctx, r, p)
	}
	if err != nil && ctx.Err() == nil {
		a.show(HookFailed{Err: err})
	}
	return result.AdditionalContext
}

func (a *Agent) checkInput(ctx context.Context, next *input) error {
	if next.promptChecked || a.options.Hooks == nil {
		return nil
	}
	if !next.isFromUser {
		a.Observe(ctx, hooks.Payload{Event: hooks.Notification, Prompt: inputText(next.message.Content)})
		return nil
	}
	r, err := a.options.Hooks.Current()
	if err != nil || !r.Has(hooks.UserPromptSubmit) {
		return err
	}
	result, err := a.apply(ctx, r, hooks.Payload{Event: hooks.UserPromptSubmit, Prompt: inputText(next.message.Content)})
	if err != nil {
		return err
	}
	next.additionalContext = result.AdditionalContext
	return ctx.Err()
}

func inputText(parts []session.Content) string {
	if len(parts) == 1 {
		return parts[0].Text
	}
	var text strings.Builder
	for _, part := range parts {
		if part.Text == "" {
			continue
		}
		if text.Len() > 0 {
			text.WriteByte('\n')
		}
		text.WriteString(part.Text)
	}
	return text.String()
}
