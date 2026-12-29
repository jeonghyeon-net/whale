package main

import (
	"slices"
	"testing"
	"time"
)

func want[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %#v, want %#v", got, want)
	}
}

func wantLines(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func typeKeys(press func(key), names ...keyName) {
	for _, name := range names {
		press({name: name})
	}
}

func speak(t *testing.T, name string) {
	t.Helper()
	spoken, place := say, zone
	t.Cleanup(func() { say, zone = spoken, place })
	if err := chooseLanguage(name); err != nil {
		t.Fatal(err)
	}
}

func inColor(t *testing.T) {
	t.Helper()
	wasEnabled := colorEnabled
	t.Cleanup(func() { colorEnabled = wasEnabled })
	colorEnabled = true
}

func chatIn(t *testing.T) *chat {
	t.Helper()
	created := &chat{feed: newFeed("/work"), changed: make(chan struct{}, 1), quit: func() {}}
	created.launch.options.Home, created.launch.options.Directory = t.TempDir(), t.TempDir()
	return created
}

func (c *chat) locked(isTrue func() bool) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return isTrue()
}

func eventually(t *testing.T, c *chat, isTrue func() bool) {
	t.Helper()
	for started := time.Now(); !c.locked(isTrue) && !t.Failed(); time.Sleep(time.Millisecond) {
		want(t, time.Since(started) < 5*time.Second, true)
	}
}
