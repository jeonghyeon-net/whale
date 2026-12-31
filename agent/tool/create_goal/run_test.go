package create_goal

import (
	"testing"
)

type created struct {
	objective string
	maxRounds int
	calls     int
}

func (c *created) Create(objective string, maxRounds int) (string, error) {
	c.calls++
	c.objective, c.maxRounds = objective, maxRounds
	return "created", nil
}

func TestCreateGoalChecksAndNormalizesArguments(t *testing.T) {
	for _, one := range []struct {
		data      string
		objective string
		maxRounds int
	}{
		{`{"objective":"  count to three  "}`, "count to three", 0},
		{`{"objective":"count","max_goal_rounds":2}`, "count", 2},
	} {
		goals := &created{}
		if _, err := (Tool{Goals: goals}).Run(t.Context(), []byte(one.data)); err != nil {
			t.Fatalf("%s: %v", one.data, err)
		}
		if goals.calls != 1 || goals.objective != one.objective || goals.maxRounds != one.maxRounds {
			t.Errorf("%s created %+v", one.data, goals)
		}
	}
	for _, data := range []string{
		`{}`,
		`{"objective":"   "}`,
		`{"objective":"count","max_goal_rounds":0}`,
		`{"objective":"count","max_goal_rounds":-1}`,
	} {
		goals := &created{}
		if _, err := (Tool{Goals: goals}).Run(t.Context(), []byte(data)); err == nil || goals.calls != 0 {
			t.Errorf("%s accepted: %+v, %v", data, goals, err)
		}
	}
}
