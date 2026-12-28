package agent

import (
	"fmt"

	"github.com/jeonghyeon-net/whale/agent/tool/update_goal"
)

func (a *Agent) SetGoal(objective string) error {
	return a.steerGoal(func(current *goal) error { return current.replace(objective) })
}

func (a *Agent) EditGoal(objective string) error {
	return a.updateGoal({Action: update_goal.Edit, Objective: objective})
}

func (a *Agent) PauseGoal() error  { return a.updateGoal({Action: update_goal.Pause}) }
func (a *Agent) ResumeGoal() error { return a.updateGoal({Action: update_goal.Resume}) }

func (a *Agent) ClearGoal() error {
	return a.steerGoal(func(current *goal) error {
		*current = {}
		return nil
	})
}

func (a *Agent) DescribeGoal() string {
	current := a.team.goal.read()
	if current.Objective == "" {
		return "there is no goal"
	}
	rounds := fmt.Sprintf("round %d", current.RoundsStarted)
	if current.MaxRounds > 0 {
		rounds += fmt.Sprintf(" of %d", current.MaxRounds)
	}
	text := fmt.Sprintf("goal: %s\n%s, %s", current.Objective, current.Phase, rounds)
	if current.BlockedReason != "" {
		text += ": " + current.BlockedReason
	}
	return text
}

func (a *Agent) updateGoal(update update_goal.Update) error {
	return a.steerGoal(func(current *goal) error { return current.update(update) })
}

func (a *Agent) steerGoal(edit func(*goal) error) error {
	_, err := a.team.goal.change(edit)
	if err == nil {
		go a.team.continueGoal()
	}
	return err
}
