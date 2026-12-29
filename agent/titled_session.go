package agent

import "errors"

type titledSession struct{ self *Agent }

func (t titledSession) SetTitle(title string) error {
	if t.self != t.self.team.lead {
		return errors.New("only the lead agent names the session")
	}
	return t.self.session.SetTitle(title)
}
