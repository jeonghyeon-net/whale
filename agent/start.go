package agent

import (
	"cmp"
	"context"
	"errors"
	"path/filepath"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/mcp"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/skill"
	"github.com/jeonghyeon-net/whale/agent/tool/web_search"
)

type Options struct {
	Home           string
	Directory      string
	Model          loop.Model
	ModelID        session.ModelID
	MaxOutputBytes int
	SearchServices []*web_search.Service
	Show           func(Name, loop.Event)
}

const bytesPerToken = 3

const restartNotice = `<system-reminder>
whale was restarted. Background jobs and subagents that were still running have stopped, and their ids and names are no longer valid.
</system-reminder>`

func Start(options Options) (*Agent, error) {
	lead := newLead(options)
	created, err := session.Create(SessionsFolder(options.Home), options.Directory, lead.team.setup, lead.sessionOptions())
	if err != nil {
		lead.team.close()
		return nil, err
	}
	lead.run(created, leadSessionID(created))
	return lead, nil
}

func Resume(path string, options Options) (*Agent, error) {
	lead := newLead(options)
	opened, err := session.Open(path, lead.sessionOptions())
	if err != nil {
		lead.team.close()
		return nil, err
	}
	notice := session.UserMessage{Content: []session.Content{{Text: restartNotice}}}
	if err := errors.Join(opened.Configure(lead.team.setup), opened.Append(notice)); err != nil {
		lead.team.close()
		return nil, errors.Join(err, opened.Close())
	}
	lead.run(opened, leadSessionID(opened))
	return lead, nil
}

func SessionsFolder(home string) string {
	return filepath.Join(home, ".whale", "sessions")
}

func leadSessionID(opened *session.Session) loop.SessionID {
	return loop.SessionID(filepath.Base(filepath.Dir(opened.Path())))
}

func newLead(options Options) *Agent {
	options.MaxOutputBytes = cmp.Or(options.MaxOutputBytes, options.Model.ContextTokens()*bytesPerToken/20)
	if options.SearchServices == nil {
		options.SearchServices = web_search.DefaultServices()
	}
	skills := skill.New(options.Home, options.Directory, options.MaxOutputBytes)
	servers := mcp.Open(context.Background(), options.Directory, options.MaxOutputBytes,
		filepath.Join(options.Home, ".whale", "mcp.json"), filepath.Join(options.Directory, ".mcp.json"))
	created := &team{options: options, skills: skills, servers: servers}
	created.lead = created.newAgent(LeadName)
	created.setup = {System: systemPrompt(options, skills, servers), Tools: loop.Definitions(created.lead.tools())}
	return created.lead
}
