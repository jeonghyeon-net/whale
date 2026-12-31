package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func configureReloadTestAgent(c *chat) {
	c.launch.options.Providers = map[loop.ProviderName]loop.Provider{"test": fakeProvider{}}
	c.launch.options.Route = agent.Route{Provider: "test", Model: "fake"}
	c.launch.options.Show = func(agent.Name, loop.Event) {}
}

func brokenServerSettings(script string, timeoutMs int) string {
	return fmt.Sprintf(`{"mcpServers":{"broken":{"command":"/bin/sh","args":["-c",%q],"startupTimeoutMs":%d}}}`, script, timeoutMs)
}

func TestCloseCancelsMCPReloadPromptly(t *testing.T) {
	c := testChatWithLife(t)
	c.lead = startLead(t, c)
	script := `echo $$ > silent.pid; exec sleep 5`
	write(t, filepath.Join(c.launch.options.Directory, ".mcp.json"), []byte(brokenServerSettings(script, 5000)))
	c.servers.checked = {}
	c.reloadChangedServers()
	marker := filepath.Join(c.launch.options.Directory, "silent.pid")
	eventually(t, c, func() bool {
		_, err := os.Stat(marker)
		return err == nil
	})
	started := time.Now()
	closed := make(chan error, 1)
	go func() { closed <- c.close() }()
	select {
	case err := <-closed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("close waited for the MCP reload startup timeout")
	}
	if took := time.Since(started); took > time.Second {
		t.Fatalf("close took %s to cancel the MCP reload", took)
	}
	content, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(content)))
	if err != nil {
		t.Fatal(err)
	}
	eventually(t, c, func() bool {
		return errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
	})
}

func TestInitialOpenDoesNotRetryBrokenServers(t *testing.T) {
	c := testChatWithLife(t)
	t.Cleanup(func() { _ = c.close() })
	configureReloadTestAgent(c)
	attempts := filepath.Join(c.launch.options.Directory, "attempts")
	write(t, filepath.Join(c.launch.options.Directory, ".mcp.json"), []byte(brokenServerSettings(`echo attempt >> attempts; exit 1`, 1000)))
	c.update(func() { c.openIn(c.launch.options.Directory, agent.Start, "", nil) })
	eventually(t, c, func() bool { return c.lead != nil && c.busy == "" })
	content, err := os.ReadFile(attempts)
	if err != nil {
		t.Fatal(err)
	}
	want(t, len(strings.Fields(string(content))), 1)
	want(t, len(c.lead.Problems()), 1)
}

func TestReplacementClosesPreviousBeforeReloadingBrokenServers(t *testing.T) {
	c := testChatWithLife(t)
	t.Cleanup(func() { _ = c.close() })
	configureReloadTestAgent(c)
	previous := startLead(t, c)
	c.lead = previous
	release := filepath.Join(c.launch.options.Directory, "second.release")
	t.Cleanup(func() { _ = os.WriteFile(release, nil, 0o600) })
	script := `count=$(cat count 2>/dev/null || echo 0)
count=$((count + 1))
echo "$count" > count
if [ "$count" -ge 2 ]; then
	: > second.started
	while [ ! -e second.release ]; do sleep 0.01; done
fi
exit 1`
	write(t, filepath.Join(c.launch.options.Directory, ".mcp.json"), []byte(brokenServerSettings(script, 5000)))
	c.update(func() { c.openIn(c.launch.options.Directory, agent.Start, "", nil) })
	started := filepath.Join(c.launch.options.Directory, "second.started")
	eventually(t, c, func() bool {
		_, err := os.Stat(started)
		return err == nil
	})
	if !c.locked(func() bool { return c.lead != nil && c.lead != previous }) {
		t.Fatal("broken servers were reloaded before the replacement was committed")
	}
	if sessionLocked(previous.SessionPath()) {
		t.Fatal("previous agent was still open when broken servers were reloaded")
	}
}

func TestDiscardedOpenClosesNewAgentWithoutReloadingBrokenServers(t *testing.T) {
	c := testChatWithLife(t)
	t.Cleanup(func() { _ = c.close() })
	configureReloadTestAgent(c)
	previous := startLead(t, c)
	c.lead = previous
	attempts := filepath.Join(c.launch.options.Directory, "attempts")
	write(t, filepath.Join(c.launch.options.Directory, ".mcp.json"), []byte(brokenServerSettings(`echo attempt >> attempts; exit 1`, 1000)))
	next := startLead(t, c)
	started, release := make(chan struct{}), make(chan struct{})
	c.update(func() {
		c.openIn(c.launch.options.Directory, func(context.Context, agent.Options) (*agent.Agent, error) {
			close(started)
			<-release
			return next, nil
		}, "", nil)
	})
	<-started
	c.update(func() { c.backgroundSeq++ })
	close(release)
	eventually(t, c, func() bool { return !sessionLocked(next.SessionPath()) })
	content, err := os.ReadFile(attempts)
	if err != nil {
		t.Fatal(err)
	}
	want(t, len(strings.Fields(string(content))), 1)
	if !sessionLocked(previous.SessionPath()) {
		t.Fatal("a discarded open closed the current lead")
	}
	want(t, c.locked(func() bool { return c.lead == previous }), true)
}

type reloadRecordingProvider struct{ model loop.Model }

func (p reloadRecordingProvider) Models(context.Context) ([]session.ModelID, error) {
	return []session.ModelID{"fake"}, nil
}

func (p reloadRecordingProvider) Model(context.Context, loop.ModelChoice) (loop.Model, error) {
	return p.model, nil
}

func (p reloadRecordingProvider) Usage(context.Context) []loop.AccountUsage { return nil }

type reloadRecordingModel struct {
	mutex sync.Mutex
	turns [][]string
}

func (*reloadRecordingModel) ContextTokens() int     { return 100_000 }
func (*reloadRecordingModel) OutputTokens() int      { return 10_000 }
func (*reloadRecordingModel) Efforts() []loop.Effort { return nil }
func (*reloadRecordingModel) ReadsImages() bool      { return false }

func (m *reloadRecordingModel) Reply(_ context.Context, request loop.Request) (loop.Reply, error) {
	tools := make([]string, 0, len(request.Context.Setup.Tools))
	for _, tool := range request.Context.Setup.Tools {
		tools = append(tools, string(tool.Name))
	}
	m.mutex.Lock()
	m.turns = append(m.turns, tools)
	m.mutex.Unlock()
	return loop.Reply{Message: session.AssistantMessage{Model: "fake", Text: "done"}}, nil
}

func (m *reloadRecordingModel) snapshot() [][]string {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return slices.Clone(m.turns)
}

func TestReplacementWaitsForBrokenReloadBeforeFirstMessageAndInput(t *testing.T) {
	c := testChatWithLife(t)
	reloadStarted := make(chan struct{})
	releaseReload := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseReload) }) }
	var attemptsMutex sync.Mutex
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var call struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		if err := json.Unmarshal(body, &call); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch call.Method {
		case "initialize":
			attemptsMutex.Lock()
			attempts++
			attempt := attempts
			attemptsMutex.Unlock()
			if attempt == 1 {
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32603,"message":"not ready"}}`, call.ID)
				return
			}
			if attempt == 2 {
				close(reloadStarted)
				<-releaseReload
			}
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"protocolVersion":"2025-06-18","capabilities":{"tools":{}},"instructions":"ready"}}`, call.ID)
		case "tools/list":
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"tools":[{"name":"ping","description":"Ping","inputSchema":{"type":"object","properties":{}}}]}}`, call.ID)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { _ = c.close() })
	configureReloadTestAgent(c)
	previous := startLead(t, c)
	c.lead = previous
	t.Cleanup(release)

	recorder := &reloadRecordingModel{}
	c.launch.options.Providers = map[loop.ProviderName]loop.Provider{"test": reloadRecordingProvider{model: recorder}}
	c.launch.options.Route = agent.Route{Provider: "test", Model: "fake"}
	settings := fmt.Sprintf(`{"mcpServers":{"srv":{"type":"http","url":%q,"startupTimeoutMs":5000}}}`, server.URL)
	write(t, filepath.Join(c.launch.options.Directory, ".mcp.json"), []byte(settings))

	openedCh := make(chan *agent.Agent, 1)
	open := func(ctx context.Context, options agent.Options) (*agent.Agent, error) {
		opened, err := agent.Start(ctx, options)
		if err == nil {
			openedCh <- opened
		}
		return opened, err
	}
	c.update(func() { c.openIn(c.launch.options.Directory, open, "first message", nil) })
	var opened *agent.Agent
	select {
	case opened = <-openedCh:
	case <-time.After(5 * time.Second):
		t.Fatal("replacement agent did not open")
	}
	select {
	case <-reloadStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("broken servers were not reloaded during replacement")
	}
	if !c.locked(func() bool { return c.lead == opened && c.busy == say.busyStarting }) {
		t.Fatal("replacement did not keep busy while closing the previous agent and reloading servers")
	}
	if sessionLocked(previous.SessionPath()) {
		t.Fatal("previous agent was still open when the replacement reload started")
	}
	c.update(func() {
		c.editor.set("wait for reload")
		c.press(key{name: keyEnter})
	})
	if !c.locked(func() bool { return c.editor.String() == "wait for reload" && len(c.feed.waiting) == 0 }) {
		t.Fatal("normal input was accepted before the replacement reload finished")
	}
	if turns := recorder.snapshot(); len(turns) != 0 {
		t.Fatalf("the first turn started before the replacement reload finished: %v", turns)
	}

	release()
	eventually(t, c, func() bool { return len(recorder.snapshot()) > 0 })
	eventually(t, c, func() bool { return !opened.IsRunning() })
	turns := recorder.snapshot()
	if len(turns) != 1 {
		t.Fatalf("expected only the first message turn, got %d: %v", len(turns), turns)
	}
	if !slices.Contains(turns[0], "mcp__srv__ping") {
		t.Fatalf("the first turn did not use the reloaded MCP server: %v", turns[0])
	}
	if opened.HasBrokenServers() {
		t.Fatal("broken servers were not reloaded before the first turn")
	}
	if !c.locked(func() bool { return c.lead == opened && c.busy == "" }) {
		t.Fatal("replacement did not finish with the new lead and cleared busy")
	}
}
