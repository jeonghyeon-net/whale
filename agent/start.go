package agent

import (
	"context"
	"errors"
	"path/filepath"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/tool/ask_user_question"
	"github.com/jeonghyeon-net/whale/agent/tool/web_search"
)

type Options struct {
	Home           string
	Directory      string
	Providers      map[loop.ProviderName]loop.Provider
	Route          Route
	SubagentModels SubagentModels
	SearchServices []*web_search.Service
	User           ask_user_question.User
	Show           func(Name, loop.Event)
	Location       *time.Location
	ContextTokens  int
	OutputTokens   int
}

const restartNotice = `<system-reminder>
whale was restarted. Background jobs and subagents that were still running have stopped, and their ids and names are no longer valid.
</system-reminder>`

func Start(ctx context.Context, options Options) (*Agent, error) {
	return start(ctx, options, func(lead *Agent) (*session.Session, error) {
		return session.Create(SessionsFolder(options.Home), options.Directory, lead.currentModel().setup, lead.sessionOptions(lead.currentModel()))
	})
}

func Resume(ctx context.Context, path string, options Options) (*Agent, error) {
	return start(ctx, options, func(lead *Agent) (*session.Session, error) {
		return lead.reopen(path)
	})
}

func Open(ctx context.Context, path string, options Options) (*Agent, error) {
	return start(ctx, options, func(lead *Agent) (*session.Session, error) { return lead.open(path) })
}

func start(ctx context.Context, options Options, open func(lead *Agent) (*session.Session, error)) (*Agent, error) {
	created := newTeam(options)
	loaded := make(chan struct{})
	created.serversLoaded = loaded
	go func() {
		defer close(loaded)
		created.servers = created.openServers(ctx)
	}()
	model, err := created.openModel(ctx, options.Route)
	if err != nil {
		if closeErr := created.close(); closeErr != nil {
			return nil, errors.Join(err, closeErr)
		}
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		if closeErr := created.close(); closeErr != nil {
			return nil, errors.Join(err, closeErr)
		}
		return nil, err
	}
	created.lead = created.newAgent(LeadName, model)
	opened, err := open(created.lead)
	if err != nil {
		created.lead.jobs.Close()
		if closeErr := created.close(); closeErr != nil {
			return nil, errors.Join(err, closeErr)
		}
		return nil, err
	}
	created.goal.load(opened.GoalPath())
	created.lead.run(opened, newSessionID(opened))
	return created.lead, nil
}

func (a *Agent) reopen(path string) (*session.Session, error) {
	opened, err := a.open(path)
	if err != nil {
		return nil, err
	}
	err = opened.Append(session.UserMessage{Content: {{Text: restartNotice}}, IsNotice: true})
	if err != nil && !errors.Is(err, session.ErrMessageTooLarge) {
		return nil, errors.Join(err, opened.Close())
	}
	return opened, nil
}

func (a *Agent) open(path string) (*session.Session, error) {
	opened, err := session.Open(path, a.sessionOptions(a.currentModel()))
	if err != nil {
		return nil, err
	}
	if err := opened.Configure(a.currentModel().setup); err != nil {
		return nil, errors.Join(err, opened.Close())
	}
	return opened, nil
}

func SessionsFolder(home string) string {
	return filepath.Join(home, ".whale", "sessions")
}
