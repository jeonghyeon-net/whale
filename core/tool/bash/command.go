package bash

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

const killGracePeriod = 3 * time.Second

func runCommand(ctx context.Context, script, directory string) (string, error) {
	output := &output{}
	defer output.close()
	command := exec.CommandContext(ctx, "bash", "-c", script)
	command.Dir = directory
	command.Env = append(os.Environ(), "NO_COLOR=1", "TERM=dumb", "PAGER=cat", "GIT_PAGER=cat", "GIT_EDITOR=true")
	command.Stdout, command.Stderr = output, output
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	command.Cancel = func() error { return signalGroup(command, syscall.SIGTERM) }
	command.WaitDelay = killGracePeriod
	err := command.Run()
	if command.ProcessState == nil {
		return "", err
	}
	if ctx.Err() != nil {
		signalGroup(command, syscall.SIGKILL)
	}
	return output.text() + exitMarker(command.ProcessState.Sys().(syscall.WaitStatus)), nil
}

func signalGroup(command *exec.Cmd, signal syscall.Signal) error {
	return syscall.Kill(-command.Process.Pid, signal)
}

func exitMarker(status syscall.WaitStatus) string {
	if status.Signaled() {
		return fmt.Sprintf("\n[killed by signal: %s]", status.Signal())
	}
	if status.ExitStatus() != 0 {
		return fmt.Sprintf("\n[exit code: %d]", status.ExitStatus())
	}
	return ""
}
