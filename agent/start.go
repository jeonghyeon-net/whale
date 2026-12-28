package agent

import (
	"context"
	"errors"
	"path/filepath"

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
	return start(ctx, options, func(lead *Agent) (*session.Session, error) { return lead.reopen(path) })
}

func start(ctx context.Context, options Options, open func(lead *Agent) (*session.Session, error)) (*Agent, error) {
	created := newTeam(options)
	model, err := created.openModel(ctx, options.Route)
	if err != nil {
		created.close()
		return nil, err
	}
	created.lead = created.newAgent(LeadName, model)
	opened, err := open(created.lead)
	if err != nil {
		created.close()
		return nil, err
	}
	folder := filepath.Dir(opened.Path())
	if err := created.goal.load(filepath.Join(folder, "goal.json")); err != nil {
		created.close()
		return nil, errors.Join(err, opened.Close())
	}
	created.lead.run(opened, loop.SessionID(filepath.Base(folder)))
	return created.lead, nil
}

func (a *Agent) reopen(path string) (*session.Session, error) {
	opened, err := session.Open(path, a.sessionOptions(a.currentModel()))
	if err != nil {
		return nil, err
	}
	notice := session.UserMessage{Content: {{Text: restartNotice}}}
	if err := errors.Join(opened.Configure(a.currentModel().setup), opened.Append(notice)); err != nil {
		return nil, errors.Join(err, opened.Close())
	}
	return opened, nil
}

func SessionsFolder(home string) string {
	return filepath.Join(home, ".whale", "sessions")
}
