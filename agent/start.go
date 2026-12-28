package agent

import (
	"cmp"
	"errors"
	"path/filepath"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/skill"
)

type Options struct {
	Home           string
	Directory      string
	Model          loop.Model
	ModelID        session.ModelID
	MaxOutputBytes int
	Tools          []loop.Tool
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
		return nil, err
	}
	lead.run(created, leadSessionID(created))
	return lead, nil
}

func Resume(path string, options Options) (*Agent, error) {
	lead := newLead(options)
	opened, err := session.Open(path, lead.sessionOptions())
	if err != nil {
		return nil, err
	}
	notice := session.UserMessage{Content: []session.Content{{Text: restartNotice}}}
	if err := errors.Join(opened.Configure(lead.team.setup), opened.Append(notice)); err != nil {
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
	skills := skill.New(options.Home, options.Directory, options.MaxOutputBytes)
	created := &team{options: options, skills: skills}
	created.lead = created.newAgent(leadName)
	created.setup = {System: systemPrompt(options, skills), Tools: loop.Definitions(created.lead.tools())}
	return created.lead
}
