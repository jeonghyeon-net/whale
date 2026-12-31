package agent

import (
	"github.com/jeonghyeon-net/whale/agent/tool/update_goal"
)

func (a *Agent) SetGoal(objective string) error {
	return a.steerGoal(func(current *Goal) error { return current.replace(objective) })
}

func (a *Agent) EditGoal(objective string) error {
	return a.updateGoal({Action: update_goal.Edit, Objective: objective})
}

func (a *Agent) PauseGoal() error  { return a.updateGoal({Action: update_goal.Pause}) }
func (a *Agent) ResumeGoal() error { return a.updateGoal({Action: update_goal.Resume}) }

func (a *Agent) ClearGoal() error {
	return a.steerGoal(func(current *Goal) error {
		*current = {}
		return nil
	})
}

func (a *Agent) Goal() Goal { return a.team.goal.read() }

func (a *Agent) updateGoal(update update_goal.Update) error {
	return a.steerGoal(func(current *Goal) error { return current.update(update) })
}

func (a *Agent) steerGoal(edit func(*Goal) error) error {
	_, err := a.team.goal.change(edit)
	if err == nil {
		a.team.goTask(a.team.continueGoal)
	}
	return err
}
