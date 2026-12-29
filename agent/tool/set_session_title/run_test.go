package set_session_title

import (
	"errors"
	"testing"
)

type fakeSession struct {
	title string
}

func (s *fakeSession) SetTitle(title string) error {
	if title == "" {
		return errors.New("the title is empty")
	}
	s.title = title
	return nil
}

func TestTheTitleReachesTheSession(t *testing.T) {
	session := &fakeSession{}
	if _, err := (Tool{Session: session}).Run(t.Context(), []byte(`{"title":"웨일 고치기"}`)); err != nil || session.title != "웨일 고치기" {
		t.Fatalf("got %q, %v", session.title, err)
	}
}

func TestAMissingTitleIsRefused(t *testing.T) {
	_, missing := Tool{Session: &fakeSession{}}.Run(t.Context(), []byte(`{}`))
	_, wrong := Tool{Session: &fakeSession{}}.Run(t.Context(), []byte(`{"title":3}`))
	if missing == nil || wrong == nil {
		t.Fatalf("got %v and %v", missing, wrong)
	}
}
