package bash

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

const maxOutputWait = 3 * time.Second

func runCommand(ctx context.Context, script, directory string) (string, error) {
	watcher, err := startWatcher()
	if err != nil {
		return "", err
	}
	defer watcher.finish()
	output := &output{}
	defer output.close()
	command := exec.CommandContext(ctx, "bash", "-c", script)
	command.Dir = directory
	command.Env = append(os.Environ(), "NO_COLOR=1", "TERM=dumb", "PAGER=cat", "GIT_PAGER=cat", "GIT_EDITOR=true", watcher.mark+"=1")
	command.Stdout, command.Stderr = output, output
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	command.Cancel = watcher.killAll
	command.WaitDelay = maxOutputWait
	if err := command.Start(); err != nil {
		return "", err
	}
	watcher.watch(command.Process.Pid)
	command.Wait()
	if ctx.Err() != nil {
		watcher.killAll()
		watcher.finish()
		syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
	}
	return output.text() + exitMarker(command.ProcessState.Sys().(syscall.WaitStatus)), nil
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
