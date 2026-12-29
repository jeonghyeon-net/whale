package main

import (
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func TestResumeScopeAndSameTitle(t *testing.T) {
	l := chatIn(t).launch
	home, here := l.options.Home, l.options.Directory
	storeSession(t, home, here)
	storeSession(t, home, here)
	storeSession(t, home, home)
	local, err := l.sessionsHere()
	want(t, err, nil)
	want(t, len(local), 2)
	local[1].LastUsed = local[0].LastUsed
	want(t, local[0].Name(), local[1].Name())
	want(t, l.sessionChoice(local[0], false).label == l.sessionChoice(local[1], false).label, false)
	all, err := l.resumeList(true, local[0].Path)
	want(t, err, nil)
	want(t, len(all), 3)
	foundHome := false
	for _, one := range all {
		if one.Directory == home {
			foundHome = strings.HasPrefix(l.sessionChoice(one, true).description, "~ · ")
		}
	}
	want(t, foundHome, true)
}

func TestResumeShowsOpenEmptySessions(t *testing.T) {
	l := chatIn(t).launch
	speak(t, "ko")
	create := func() *session.Session {
		s, err := session.Create(agent.SessionsFolder(l.options.Home), l.options.Directory, {}, {ContextTokens: 10_000, OutputTokens: 1_000})
		want(t, err, nil)
		return s
	}
	current, other := create(), create()
	defer current.Close()
	for _, all := range []bool{false, true} {
		list, err := l.resumeList(all, current.Path())
		want(t, err, nil)
		want(t, len(list), 2)
		p := l.sessionPicker(list, all, current.Path())
		want(t, list[p.current].Path, current.Path())
		want(t, p.choices[p.current].tint, green)
		want(t, p.choices[1-p.current].tint, yellow)
		for i, one := range list {
			want(t, p.choices[i].label, l.sessionChoice(one, all).label)
		}
	}
	want(t, other.Close(), nil)
	list, err := l.resumeList(false, current.Path())
	want(t, err, nil)
	want(t, len(list), 1)
	want(t, list[0].Path, current.Path())
}

func TestResumeFlagChoosesASessionAtStartup(t *testing.T) {
	home := homeWith(t, `{"model":"ollama/a"}`)
	read, err := readLaunch(home, "/work", []string{"-r"})
	want(t, err, nil)
	want(t, read.isResuming, true)
	want(t, read.isContinued, false)
	read, err = readLaunch(home, "/work", []string{"-c", "-r"})
	want(t, err, nil)
	want(t, read.isResuming, true)
	want(t, read.isContinued, false)
}

func readyToResume(t *testing.T) *chat {
	t.Helper()
	c := chatIn(t)
	c.launch.options.Providers = map[loop.ProviderName]loop.Provider{"test": fakeProvider{}}
	c.launch.options.Route = agent.Route{Provider: "test", Model: "fake"}
	c.launch.options.Show = func(agent.Name, loop.Event) {}
	c.launch.isResuming = true
	t.Cleanup(func() {
		c.mutex.Lock()
		lead := c.lead
		c.mutex.Unlock()
		if lead != nil {
			lead.Close()
		}
	})
	return c
}

func TestResumeFlagSelectsASessionFromAnotherFolder(t *testing.T) {
	c := readyToResume(t)
	home, here := c.launch.options.Home, c.launch.options.Directory
	storeSession(t, home, here)
	storeSession(t, home, home)
	c.update(func() { c.startSession() })
	want(t, len(c.pickers), 1)
	p := c.pickers[0]
	want(t, len(p.choices), 2)
	index := -1
	for at, item := range p.choices {
		if strings.HasPrefix(item.description, "~ · ") {
			index = at
		}
	}
	want(t, index >= 0, true)
	c.update(func() {
		p.current = index
		c.pressPicker(p, key{name: keyEnter})
	})
	eventually(t, c, func() bool { return c.lead != nil })
	stored, err := session.Recent(agent.SessionsFolder(home), 10)
	want(t, err, nil)
	path := ""
	for _, one := range stored {
		if one.Directory == home {
			path = one.Path
		}
	}
	c.mutex.Lock()
	directory, resumed := c.launch.options.Directory, c.lead.SessionPath()
	c.mutex.Unlock()
	want(t, directory, home)
	want(t, resumed, path)
}

func TestResumeFlagCancelStartsANewSession(t *testing.T) {
	c := readyToResume(t)
	home, here := c.launch.options.Home, c.launch.options.Directory
	storeSession(t, home, here)
	before, err := session.Recent(agent.SessionsFolder(home), 10)
	want(t, err, nil)
	want(t, len(before), 1)
	c.update(func() { c.startSession() })
	want(t, len(c.pickers), 1)
	c.update(func() { c.pressPicker(c.pickers[0], key{name: keyEscape}) })
	eventually(t, c, func() bool { return c.lead != nil })
	stored, err := session.Recent(agent.SessionsFolder(home), 10)
	want(t, err, nil)
	want(t, len(stored), 2)
	c.mutex.Lock()
	directory, opened := c.launch.options.Directory, c.lead.SessionPath()
	c.mutex.Unlock()
	want(t, directory, here)
	want(t, opened != before[0].Path, true)
}

func TestResumeFlagRetriesLockedSession(t *testing.T) {
	c := readyToResume(t)
	s, err := session.Create(agent.SessionsFolder(c.launch.options.Home), c.launch.options.Directory, {}, {ContextTokens: 10_000, OutputTokens: 1_000})
	want(t, err, nil)
	want(t, s.Append(session.UserMessage{Content: {{Text: "question"}}}), nil)
	c.update(c.startSession)
	p := c.pickers[0]
	c.update(func() {
		c.pressPicker(p, key{name: keyText, text: "ques"})
		c.pressPicker(p, key{name: keyEnter})
	})
	eventually(t, c, func() bool { return c.busy == "" && len(c.pickers) == 1 && c.pickers[0] == p })
	want(t, p.typed.String(), "ques")
	want(t, s.Close(), nil)
	c.update(func() { c.pressPicker(p, key{name: keyEnter}) })
	eventually(t, c, func() bool { return c.lead != nil && c.lead.SessionPath() == s.Path() })
}
