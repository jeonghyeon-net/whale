package mcp

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestBrokenServersDoNotStopTheOthers(t *testing.T) {
	t.Setenv("FAKE_MODE", "sessions")
	global := writeSettings(t, `{"mcpServers":{"fake":{"command":"missing"},"off":{"command":"missing"},"bad":{"args":3}}}`)
	project := writeSettings(t, `{"mcpServers":{
		"fake":`+settingsOf("${FAKE_MODE}", "")+`,
		"off":{"command":"missing","disabled":true},
		"gone":{"command":"whale-missing-command"},
		"old":{"type":"sse","url":"http://localhost"},
		"empty":{},
		"unset":{"command":"true","args":["${WHALE_UNSET}","${WHALE_UNSET:-x}"]},
		"silent":`+settingsOf("silent", `,"startupTimeoutMs":300`)+`}}`)
	broken := writeSettings(t, `{"mcpServers":`)
	started := time.Now()
	opened := Open(t.Context(), t.TempDir(), 1000, global, "/missing/mcp.json", broken, project)
	defer opened.Close()
	if time.Since(started) > 5*time.Second {
		t.Fatalf("took %s", time.Since(started))
	}
	wantText(t, opened.mustRun(t, "text.echo", `{"text":"hi"}`), "hi")
	problems := fmt.Sprint(opened.Problems())
	for _, want := range []string{
		broken + ": ", `"bad": json: `, `"gone": exec: `, `"old": the deprecated HTTP+SSE`, `"empty": the settings need`,
		`"unset": the environment variable in ${WHALE_UNSET} is not set`, `"unset": the server stopped (exit status 0)`,
		`"silent": the server did not start within 300ms`,
	} {
		wantContains(t, problems, want)
	}
	if len(opened.Problems()) != 8 || strings.Contains(problems, `"off"`) {
		t.Fatal(problems)
	}
}

func TestVariablesExpandLikeClaudeCode(t *testing.T) {
	t.Setenv("WHALE_SET", "value")
	t.Setenv("WHALE_EMPTY", "")
	cases := map[string]string{
		"a ${WHALE_SET} b":     "a value b",
		"${WHALE_UNSET:-x:-y}": "x:-y",
		"${WHALE_UNSET:-}":     "",
		"${WHALE_EMPTY:-x}":    "",
		"${WHALE_UNSET}":       "${WHALE_UNSET}",
		"$WHALE_SET":           "$WHALE_SET",
	}
	for text, want := range cases {
		var expanded expandedText
		expanded.UnmarshalText([]byte(text))
		wantText(t, string(expanded), want)
	}
}
