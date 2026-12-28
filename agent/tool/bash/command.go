package bash

import (
	"context"
	"io"
	"os"
	"os/exec"
	"syscall"
	"time"
)

const maxOutputWait = 3 * time.Second

type command struct {
	alive   context.Context
	process *exec.Cmd
	watcher *watcher
}

func startCommand(alive context.Context, script, directory string, output io.Writer) (*command, error) {
	watcher, err := startWatcher()
	if err != nil {
		return nil, err
	}
	process := exec.CommandContext(alive, "bash", "-c", script)
	process.Dir = directory
	process.Env = append(os.Environ(), "NO_COLOR=1", "TERM=dumb", "PAGER=cat", "GIT_PAGER=cat", "GIT_EDITOR=true", watcher.mark+"=1")
	process.Stdout, process.Stderr = output, output
	process.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	process.Cancel = watcher.killAll
	process.WaitDelay = maxOutputWait
	if err := process.Start(); err != nil {
		watcher.finish()
		return nil, err
	}
	watcher.watch(process.Process.Pid)
	return {alive: alive, process: process, watcher: watcher}, nil
}

func (c *command) wait() outcome {
	err := c.process.Wait()
	wasStopped := c.alive.Err() != nil
	if wasStopped {
		c.watcher.killAll()
	}
	c.watcher.finish()
	if wasStopped {
		syscall.Kill(-c.process.Process.Pid, syscall.SIGKILL)
	}
	return newOutcome(c.process.ProcessState, err, wasStopped)
}
