package loop

import (
	"context"
	"github.com/jeonghyeon-net/whale/agent/hooks"
)

func (a *Agent) hook(ctx context.Context, p hooks.Payload) error {
	p.Agent = a.options.AgentName
	p.Session = string(a.options.SessionID)
	return a.options.Hooks.Run(ctx, p)
}

// Observers must not turn an already successful operation into a retry.
func (a *Agent) observe(ctx context.Context, p hooks.Payload) {
	if err := a.hook(ctx, p); err != nil && ctx.Err() == nil {
		a.show(HookFailed{Err: err})
	}
}
