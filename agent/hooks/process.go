package hooks

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unicode"
)

const maxDiagnostic = 2048

type diagnostic []byte

func (d *diagnostic) Write(p []byte) (int, error) {
	// Keep draining the pipe even when the diagnostic is full.
	*d = append(*d, p[:min(len(p), maxDiagnostic-len(*d))]...)
	return len(p), nil
}

func execute(ctx context.Context, cwd, command string, payload []byte) error {
	var stderr diagnostic
	cmd := exec.CommandContext(ctx, "/bin/sh", "-c", command)
	cmd.Dir = cwd
	cmd.Env = append(cmd.Environ(), "WHALE_HOOK_ACTIVE=1")
	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stderr = &stderr // nil stdout goes directly to the null device.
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
	if err == nil || len(stderr) == 0 {
		return err
	}
	message := strings.Map(func(r rune) rune {
		if r == unicode.ReplacementChar || !unicode.IsPrint(r) {
			return ' '
		}
		return r
	}, string(stderr))
	if message = strings.TrimSpace(message); message == "" {
		return err
	}
	return fmt.Errorf("%w: %s", err, message)
}
