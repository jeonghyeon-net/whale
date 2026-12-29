package hooks

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unicode"
)

const maxDiagnostic = 2048

type capture struct {
	data       []byte
	limit      int
	onOverflow context.CancelFunc
}

func (c *capture) Write(p []byte) (int, error) {
	n := min(len(p), c.limit-len(c.data))
	c.data = append(c.data, p[:n]...)
	if n < len(p) && c.onOverflow != nil {
		c.onOverflow()
		c.onOverflow = nil
	}
	return len(p), nil
}

// os/exec uses io.Copy for each output pipe. Avoid its 32 KiB scratch allocation
// on the overwhelmingly common empty-stderr or short-response path.
func (c *capture) ReadFrom(src io.Reader) (int64, error) {
	return io.CopyBuffer(struct{ io.Writer }{c}, struct{ io.Reader }{src}, make([]byte, 1024))
}

func execute(ctx context.Context, cwd, command string, payload []byte) error {
	return launch(ctx, cwd, command, payload, nil)
}

func launch(ctx context.Context, cwd, command string, payload []byte, stdout io.Writer) error {
	stderr := capture{limit: maxDiagnostic}
	cmd := exec.CommandContext(ctx, "/bin/sh", "-c", command)
	cmd.Dir = cwd
	cmd.Env = append(cmd.Environ(), "WHALE_HOOK_ACTIVE=1")
	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stderr = &stderr
	cmd.Stdout = stdout // nil stdout goes directly to the null device.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = 250 * time.Millisecond
	cmd.Cancel = func() error {
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	err := cmd.Run()
	if cmd.ProcessState != nil {
		// The shell may exit before its children, even on success.
		_ = cmd.Cancel()
	}
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if err == nil || len(stderr.data) == 0 {
		return err
	}
	if message := cleanDiagnostic(string(stderr.data)); message != "" {
		return fmt.Errorf("%w: %s", err, message)
	}
	return err
}

func cleanDiagnostic(s string) string {
	message := strings.Map(func(r rune) rune {
		if r == unicode.ReplacementChar || !unicode.IsPrint(r) {
			return ' '
		}
		return r
	}, s[:min(len(s), maxDiagnostic)])
	return strings.TrimSpace(message)
}
