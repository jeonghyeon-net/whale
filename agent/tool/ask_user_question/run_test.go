package ask_user_question

import (
	"context"
	"testing"
)

type firstOption struct{}

func (firstOption) Ask(_ context.Context, questions []Question) ([]Answer, error) {
	return {{ID: questions[0].ID, Selected: {questions[0].Options[0].Label}}}, nil
}

func TestAnswersKeepTheQuestionID(t *testing.T) {
	asked := `{"questions":[{"id":"db","question":"Which one?","options":[{"label":"SQLite"},{"label":"None"}]}]}`
	text, err := Tool{User: firstOption{}}.Run(t.Context(), []byte(asked))
	if err != nil || text != `{"answers":[{"id":"db","selected":["SQLite"]}]}` {
		t.Fatal(text, err)
	}
	if _, err := (Tool{}).Run(t.Context(), []byte(`{"questions":[]}`)); err == nil {
		t.Fatal("no question was accepted")
	}
}

func TestParametersAreValid(t *testing.T) {
	if !(Tool{}).Parameters().IsValid() {
		t.Fatal(Tool{}.Parameters())
	}
}
