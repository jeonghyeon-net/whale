package agent

import (
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/skill"
)

func (a *Agent) Skills() []skill.Description { return a.currentModel().skills.ForUser() }

func (a *Agent) UseSkill(name string, request ...session.Content) error {
	content, err := a.currentModel().skills.LoadForUser(name)
	if err == nil {
		a.Send(append([]session.Content{{Text: content}}, request...)...)
	}
	return err
}

func (a *Agent) DescribeSkills() string { return a.currentModel().skills.Describe() }
