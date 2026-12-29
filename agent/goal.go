package agent

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sync"

	"github.com/jeonghyeon-net/whale/agent/tool/update_goal"
)

type goalPhase string

const (
	goalActive   goalPhase = "active"
	goalPaused   goalPhase = "paused"
	goalBlocked  goalPhase = "blocked"
	goalComplete goalPhase = "complete"
)

type Goal struct {
	Objective     string    `json:"objective"`
	Phase         goalPhase `json:"phase"`
	RoundsStarted int       `json:"roundsStarted"`
	MaxRounds     int       `json:"maxGoalRounds,omitzero"`
	BlockedReason string    `json:"blockedReason,omitzero"`
}

type savedGoal struct {
	mutex   sync.Mutex
	path    string
	current Goal
	problem error
}

func (s *savedGoal) load(path string) {
	s.path = path
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err == nil {
		err = json.Unmarshal(content, &s.current)
	}
	if err != nil {
		s.current, s.problem = {}, fmt.Errorf("the goal could not be read: %s: %w", path, err)
	}
	s.pause()
}

func (s *savedGoal) change(edit func(*Goal) error) (Goal, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	next := s.current
	if err := edit(&next); err != nil {
		return next, err
	}
	content, err := json.Marshal(next)
	if err != nil {
		return next, err
	}
	if err := s.save(content); err != nil {
		return next, err
	}
	s.current = next
	return next, nil
}

func (s *savedGoal) save(content []byte) error {
	file, err := os.Create(s.path + ".new")
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	if err := errors.Join(err, file.Sync(), file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), s.path)
}

func (s *savedGoal) read() Goal {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.current
}

func (s *savedGoal) isActive() bool { return s.read().Phase == goalActive }

func (s *savedGoal) pause() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.current.Phase == goalActive {
		s.current.Phase = goalPaused
	}
}

func (g *Goal) start(objective string, maxRounds int) error {
	if g.Phase == goalActive {
		return errors.New("there is already an active goal; edit it or mark it complete")
	}
	*g = {Objective: objective, Phase: goalActive, MaxRounds: maxRounds}
	return nil
}

func (g *Goal) replace(objective string) error {
	if g.Objective != "" && g.Phase != goalComplete {
		return fmt.Errorf("there is already a goal, and it is %s; edit or clear it first", g.Phase)
	}
	return g.start(objective, 0)
}

func (g *Goal) update(update update_goal.Update) error {
	if g.Objective == "" || g.Phase == goalComplete {
		return errors.New("there is no unfinished goal")
	}
	switch update.Action {
	case update_goal.Edit:
		g.edit(update)
	case update_goal.Pause:
		g.Phase = goalPaused
	case update_goal.Resume:
		return g.resume()
	case update_goal.Complete:
		g.Phase = goalComplete
	case update_goal.Blocked:
		return g.block(update.BlockedReason)
	default:
		return fmt.Errorf("unknown action %q", update.Action)
	}
	return nil
}

func (g *Goal) edit(update update_goal.Update) {
	if update.Objective != "" {
		g.Objective = update.Objective
	}
	if update.MaxRounds != 0 {
		g.MaxRounds = update.MaxRounds
	}
}

func (g *Goal) resume() error {
	if g.isOutOfRounds() {
		return fmt.Errorf("all %d rounds are used; raise max_goal_rounds with action edit first", g.MaxRounds)
	}
	g.Phase, g.BlockedReason = goalActive, ""
	return nil
}

const roundsBeforeBlocked = 3

func (g *Goal) block(reason string) error {
	if g.RoundsStarted < roundsBeforeBlocked {
		return fmt.Errorf("blocked requires at least %d consecutive goal rounds; current round is %d", roundsBeforeBlocked, g.RoundsStarted)
	}
	g.Phase, g.BlockedReason = goalBlocked, reason
	return nil
}

func (g *Goal) isOutOfRounds() bool {
	return g.MaxRounds > 0 && g.RoundsStarted >= g.MaxRounds
}

func (g Goal) Rounds() string {
	if g.MaxRounds == 0 {
		return fmt.Sprint(g.RoundsStarted)
	}
	return fmt.Sprintf("%d/%d", g.RoundsStarted, g.MaxRounds)
}
