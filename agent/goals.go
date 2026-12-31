package agent

import (
	"encoding/json/v2"
	"errors"
	"fmt"

	"github.com/jeonghyeon-net/whale/agent/tool/update_goal"
)

const goalRound = `<goal_round>
Objective: %q
Round: %s

Continue working toward the objective in this same session. Treat the current workspace, tool results, and durable session state as authoritative; inspect them instead of assuming earlier narration is still current. Make concrete progress and verify the result. Before claiming completion, gather evidence that the whole objective is achieved, read the current goal, and mark it complete. If work remains, leave the goal active for the next round. Follow the goal guidance before reporting a blocker.
</goal_round>`

const goalEnding = `
This autonomous run is ending. Write the closing message to the user now: state the outcome, what was done and how it was verified, point to the concrete results, and say what the user should review or, if blocked, exactly what you need to continue. Report only what this session actually establishes. Do not call any more tools in this run.`

type goals struct {
	self *Agent
}

func (g goals) Create(objective string, maxRounds int) (string, error) {
	return g.change(func(current *Goal) error { return current.start(objective, maxRounds) })
}

func (g goals) Update(update update_goal.Update) (string, error) {
	text, err := g.change(func(current *Goal) error { return current.update(update) })
	if err == nil && (update.Action == update_goal.Complete || update.Action == update_goal.Blocked) {
		text += goalEnding
	}
	return text, err
}

func (g goals) Describe() (string, error) {
	current := g.self.team.goal.read()
	if current.Objective == "" {
		return "There is no goal.", nil
	}
	return current.describe(), nil
}

func (g goals) change(edit func(*Goal) error) (string, error) {
	if g.self != g.self.team.lead {
		return "", errors.New("only the lead agent can change the goal")
	}
	changed, err := g.self.team.goal.change(edit)
	if err != nil {
		return "", err
	}
	return changed.describe(), nil
}

func (g Goal) describe() string {
	text, _ := json.Marshal(g)
	return string(text)
}

func (t *team) continueAfter(finished *Agent, err error) {
	if finished == t.lead && err != nil {
		t.goal.pause()
	}
	t.goTask(func() {
		if err := finished.loop.Wait(t.lifetime); err != nil || t.lifetime.Err() != nil {
			return
		}
		t.sleepIfIdle(finished)
		if t.lifetime.Err() != nil {
			return
		}
		t.continueGoal()
	})
}

func (t *team) continueGoal() {
	if err := t.lead.loop.Wait(t.lifetime); err != nil {
		return
	}
	if t.lead.IsRunning() {
		return
	}
	t.mutex.Lock()
	if t.isClosed || t.lifetime.Err() != nil || !t.goal.isActive() || t.goalStarting {
		t.mutex.Unlock()
		return
	}
	t.goalStarting = true
	t.tasks.Add(1)
	t.mutex.Unlock()
	defer func() {
		t.mutex.Lock()
		t.goalStarting = false
		t.mutex.Unlock()
		t.tasks.Done()
	}()
	if t.lead.IsRunning() || t.isAnyMemberBusy() {
		return
	}
	started, err := t.goal.change((*Goal).startRound)
	t.mutex.Lock()
	closed := t.isClosed || t.lifetime.Err() != nil
	t.mutex.Unlock()
	if closed || err == errGoalStopped {
		return
	}
	if err != nil {
		t.goal.pause()
		t.lead.loop.Notify("The goal is paused because its next round could not be saved: " + err.Error())
		return
	}
	t.lead.loop.Notify(started.prompt() + t.runningJobs())
}

func (t *team) runningJobs() string {
	if !t.lead.jobs.AreRunning() {
		return ""
	}
	return "\n\nBackground jobs:\n" + t.lead.jobs.List() + "\nIf the next step depends on one that is still running, call job_output with wait: true instead of ending the turn."
}

var errGoalStopped = errors.New("the goal is no longer active")

func (g *Goal) startRound() error {
	if g.Phase != goalActive {
		return errGoalStopped
	}
	if g.isOutOfRounds() {
		g.Phase, g.BlockedReason = goalBlocked, fmt.Sprintf("all %d rounds are used", g.MaxRounds)
		return nil
	}
	g.RoundsStarted++
	return nil
}

func (g Goal) prompt() string {
	if g.Phase == goalBlocked {
		return "The goal stopped: " + g.BlockedReason + "." + goalEnding
	}
	return fmt.Sprintf(goalRound, g.Objective, g.Rounds())
}
