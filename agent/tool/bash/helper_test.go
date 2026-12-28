package bash

import (
	"encoding/json/jsontext"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

const maxOutputBytes = 64_000

func TestMain(m *testing.M) {
	if filepath.Base(os.Args[0]) == "setsid" {
		if len(os.Args) < 2 {
			panic("setsid: missing command")
		}
		if _, err := syscall.Setsid(); err != nil {
			panic(err)
		}
		program, err := exec.LookPath(os.Args[1])
		if err != nil {
			panic(err)
		}
		if err := syscall.Exec(program, os.Args[1:], os.Environ()); err != nil {
			panic(err)
		}
	}
	home, err := os.MkdirTemp(os.Getenv("WHALE_DIRECTORY"), "whale")
	if err != nil {
		panic(err)
	}
	tools, err := os.MkdirTemp("", "whale-tools")
	if err != nil {
		os.RemoveAll(home)
		panic(err)
	}
	executable, err := os.Executable()
	if err != nil {
		os.RemoveAll(home)
		os.RemoveAll(tools)
		panic(err)
	}
	if err := os.Symlink(executable, filepath.Join(tools, "setsid")); err != nil {
		os.RemoveAll(home)
		os.RemoveAll(tools)
		panic(err)
	}
	os.Setenv("PATH", tools+string(os.PathListSeparator)+os.Getenv("PATH"))
	os.Setenv("HOME", home)
	os.Setenv("XDG_CACHE_HOME", home)
	code := m.Run()
	os.RemoveAll(home)
	os.RemoveAll(tools)
	os.Exit(code)
}

type heard chan string

func (h heard) Hear(notice string) { h <- notice }
func (heard) Rest()                {}

func jobsFor(listener heard, maxOutputBytes int) *Jobs {
	jobs := NewJobs()
	jobs.Serve(listener, maxOutputBytes)
	return jobs
}

func newTool(t *testing.T, directory string) (Tool, <-chan string) {
	t.Helper()
	notices := make(chan string, 200)
	jobs := jobsFor(heard(notices), maxOutputBytes)
	t.Cleanup(jobs.Close)
	return {Directory: directory, Jobs: jobs}, notices
}

func (t Tool) mustRun(test *testing.T, arguments string) string {
	test.Helper()
	text, err := t.Run(test.Context(), jsontext.Value(arguments))
	if err != nil {
		test.Fatal(err)
	}
	return text
}

func (t Tool) mustStart(test *testing.T, command string) string {
	test.Helper()
	text := t.mustRun(test, `{"run_in_background": true, "command": "`+command+`"}`)
	id, found := strings.CutPrefix(text, "started background job ")
	if !found {
		test.Fatalf("got %q", text)
	}
	return id
}

func (t Tool) mustRead(test *testing.T, id string, wait time.Duration) string {
	test.Helper()
	text, err := t.Jobs.Output(test.Context(), id, wait)
	if err != nil {
		test.Fatal(err)
	}
	return text
}

func mustRun(t *testing.T, directory string, arguments string) string {
	t.Helper()
	tool, _ := newTool(t, directory)
	return tool.mustRun(t, arguments)
}

func mustFail(t *testing.T, directory string, arguments string) string {
	t.Helper()
	tool, _ := newTool(t, directory)
	text, err := tool.Run(t.Context(), jsontext.Value(arguments))
	if err == nil {
		t.Fatalf("got %q, want an error", text)
	}
	return err.Error()
}

func wantContains(t *testing.T, text, want string) {
	t.Helper()
	if !strings.Contains(text, want) {
		t.Fatalf("got %.300q, want it to contain %q", text, want)
	}
}

func wantText(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("got %.300q, want %q", got, want)
	}
}

func wantNoNotice(t *testing.T, notices <-chan string) {
	t.Helper()
	select {
	case notice := <-notices:
		t.Fatalf("unexpected notice %q", notice)
	case <-time.After(100 * time.Millisecond):
	}
}

const writeAlive = `while true; do date +%s%N > alive; sleep 0.05; done`

func waitForAlive(t *testing.T, directory string) {
	t.Helper()
	var content []byte
	for started := time.Now(); len(content) == 0 && time.Since(started) < 5*time.Second; {
		time.Sleep(20 * time.Millisecond)
		content, _ = os.ReadFile(filepath.Join(directory, "alive"))
	}
	if len(content) == 0 {
		t.Fatal("the child never started")
	}
}

func wantStopped(t *testing.T, directory string) {
	t.Helper()
	before := readAlive(t, directory)
	time.Sleep(200 * time.Millisecond)
	if readAlive(t, directory) != before {
		t.Fatal("a child is still running")
	}
}

func readAlive(t *testing.T, directory string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(directory, "alive"))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}
