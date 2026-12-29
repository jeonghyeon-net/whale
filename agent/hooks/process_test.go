package hooks

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestExecuteInput(t *testing.T) {
	dir := t.TempDir()
	payload := `{"command":"$(exit 1)"}`
	err := execute(t.Context(), dir, `test "$WHALE_HOOK_ACTIVE" = 1 && cat > received`, []byte(payload))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "received")); err != nil || string(got) != payload {
		t.Fatalf("received %q, %v", got, err)
	}
}

func TestExecuteDiagnostic(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	err := execute(ctx, t.TempDir(), `printf '\033[31mdenied\n\r' >&2; yes x | head -c 1000000 >&2; exit 2`, nil)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 2 {
		t.Fatalf("unexpected error: %v", err)
	}
	msg := err.Error()
	if strings.ContainsAny(msg, "\033\n\r") || !strings.Contains(msg, "denied") || len(msg) > maxDiagnostic+32 {
		t.Fatalf("bad diagnostic: %q", msg)
	}
}

func TestExecuteKillsChildren(t *testing.T) {
	for _, tc := range []struct {
		name, end string
		want      error
	}{
		{"cancel", "wait", context.DeadlineExceeded},
		{"inherited pipe", "exit 0", exec.ErrWaitDelay},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			err := execute(ctx, dir, "sleep 10 & echo $! > pid; "+tc.end, nil)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			data, err := os.ReadFile(filepath.Join(dir, "pid"))
			if err != nil {
				t.Fatal(err)
			}
			pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
			if err != nil || pid <= 0 {
				t.Fatalf("bad pid %q", data)
			}
			deadline := time.Now().Add(time.Second)
			for syscall.Kill(pid, 0) == nil {
				if time.Now().After(deadline) {
					t.Fatalf("child %d still running", pid)
				}
				time.Sleep(10 * time.Millisecond)
			}
		})
	}
}
