package agent

import (
	"errors"

	"github.com/jeonghyeon-net/whale/agent/tool/session_title"
)

type sessionTitles struct {
	team *team
}

func (s sessionTitles) SetTitle(title string) error {
	if s.team == nil || s.team.lead == nil || s.team.lead.session == nil {
		return errors.New("there is no active session")
	}
	return s.team.lead.session.SetTitle(title)
}

var _ session_title.Setter = sessionTitles{}
