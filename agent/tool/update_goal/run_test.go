package update_goal

import "testing"

type updated struct {
	update Update
	calls  int
}

func (u *updated) Update(update Update) (string, error) {
	u.calls++
	u.update = update
	return "updated", nil
}

func TestUpdateGoalChecksAndNormalizesArguments(t *testing.T) {
	for _, one := range []struct {
		data   string
		action Action
		obj    string
		rounds int
		reason string
	}{
		{`{"action":"edit","objective":"  new goal  "}`, Edit, "new goal", 0, ""},
		{`{"action":"edit","max_goal_rounds":5}`, Edit, "", 5, ""},
		{`{"action":"edit","objective":"goal","max_goal_rounds":2}`, Edit, "goal", 2, ""},
		{`{"action":"pause"}`, Pause, "", 0, ""},
		{`{"action":"resume"}`, Resume, "", 0, ""},
		{`{"action":"complete"}`, Complete, "", 0, ""},
		{`{"action":"blocked","blocked_reason":"waiting"}`, Blocked, "", 0, "waiting"},
	} {
		goals := &updated{}
		if _, err := (Tool{Goals: goals}).Run(t.Context(), []byte(one.data)); err != nil {
			t.Fatalf("%s: %v", one.data, err)
		}
		if goals.calls != 1 || goals.update.Action != one.action || goals.update.Objective != one.obj ||
			goals.update.MaxRounds != one.rounds || goals.update.BlockedReason != one.reason {
			t.Errorf("%s updated %+v", one.data, goals.update)
		}
	}
	for _, data := range []string{
		`{}`,
		`{"action":"unknown"}`,
		`{"action":"edit"}`,
		`{"action":"edit","objective":"   "}`,
		`{"action":"edit","max_goal_rounds":0}`,
		`{"action":"edit","max_goal_rounds":-1}`,
		`{"action":"pause","objective":"goal"}`,
		`{"action":"complete","max_goal_rounds":0}`,
		`{"action":"resume","max_goal_rounds":2}`,
		`{"action":"blocked"}`,
		`{"action":"blocked","blocked_reason":"   "}`,
	} {
		goals := &updated{}
		if _, err := (Tool{Goals: goals}).Run(t.Context(), []byte(data)); err == nil || goals.calls != 0 {
			t.Errorf("%s accepted: %+v, %v", data, goals, err)
		}
	}
}
