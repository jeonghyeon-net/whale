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

type goal struct {
	Objective     string    `json:"objective"`
	Phase         goalPhase `json:"phase"`
	RoundsStarted int       `json:"roundsStarted"`
	MaxRounds     int       `json:"maxGoalRounds,omitzero"`
	BlockedReason string    `json:"blockedReason,omitzero"`
}

type savedGoal struct {
	mutex   sync.Mutex
	path    string
	current goal
}

func (s *savedGoal) load(path string) error {
	s.path = path
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(content, &s.current); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	s.pause()
	return nil
}

func (s *savedGoal) change(edit func(*goal) error) (goal, error) {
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
	temporary := s.path + ".new"
	if err := os.WriteFile(temporary, content, 0o600); err != nil {
		return next, err
	}
	if err := os.Rename(temporary, s.path); err != nil {
		return next, err
	}
	s.current = next
	return next, nil
}

func (s *savedGoal) read() goal {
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

func (g *goal) start(objective string, maxRounds int) error {
	if g.Phase == goalActive {
		return errors.New("there is already an active goal; edit it or mark it complete")
	}
	*g = {Objective: objective, Phase: goalActive, MaxRounds: maxRounds}
	return nil
}

func (g *goal) replace(objective string) error {
	if g.Objective != "" && g.Phase != goalComplete {
		return fmt.Errorf("there is already a goal, and it is %s; edit or clear it first", g.Phase)
	}
	return g.start(objective, 0)
}

func (g *goal) update(update update_goal.Update) error {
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

func (g *goal) edit(update update_goal.Update) {
	if update.Objective != "" {
		g.Objective = update.Objective
	}
	if update.MaxRounds != 0 {
		g.MaxRounds = update.MaxRounds
	}
}

func (g *goal) resume() error {
	if g.isOutOfRounds() {
		return fmt.Errorf("all %d rounds are used; raise max_goal_rounds with action edit first", g.MaxRounds)
	}
	g.Phase, g.BlockedReason = goalActive, ""
	return nil
}

const roundsBeforeBlocked = 3

func (g *goal) block(reason string) error {
	if g.RoundsStarted < roundsBeforeBlocked {
		return fmt.Errorf("blocked requires at least %d consecutive goal rounds; current round is %d", roundsBeforeBlocked, g.RoundsStarted)
	}
	g.Phase, g.BlockedReason = goalBlocked, reason
	return nil
}

func (g *goal) isOutOfRounds() bool {
	return g.MaxRounds > 0 && g.RoundsStarted >= g.MaxRounds
}
