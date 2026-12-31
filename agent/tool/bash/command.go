package bash

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

const maxOutputWait = 3 * time.Second

type command struct {
	alive   context.Context
	process *exec.Cmd
	watcher *watcher
	drained chan struct{}
	reader  *os.File
	closing *sync.Once
}

func startCommand(alive context.Context, script, directory string, output io.Writer) (*command, error) {
	if err := requireFolder(directory); err != nil {
		return nil, err
	}
	watcher, err := startWatcher()
	if err != nil {
		return nil, err
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		watcher.finish()
		return nil, err
	}
	defer writer.Close()
	process := exec.CommandContext(alive, "bash", "-c", script)
	process.Dir = directory
	process.Env = append(os.Environ(), "NO_COLOR=1", "TERM=dumb", "PAGER=cat", "GIT_PAGER=cat", "GIT_EDITOR=true", watcher.mark+"=1")
	process.Stdout, process.Stderr = writer, writer
	process.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	process.Cancel = watcher.killAll
	if err := process.Start(); err != nil {
		reader.Close()
		watcher.finish()
		return nil, err
	}
	watcher.watch(process.Process.Pid)
	closing := &sync.Once{}
	started := &command{alive: alive, process: process, watcher: watcher, drained: make(chan struct{}), reader: reader, closing: closing}
	go drain(reader, output, closing, started.drained)
	return started, nil
}

func requireFolder(directory string) error {
	info, err := os.Stat(directory)
	if err != nil {
		return fmt.Errorf("workdir: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("workdir: %s is not a directory", directory)
	}
	return nil
}

// A child may keep the pipe open indefinitely. Don't retain the command,
// including its script and environment, while draining that pipe.
func drain(reader *os.File, output io.Writer, closing *sync.Once, drained chan<- struct{}) {
	_, _ = io.Copy(output, reader)
	closing.Do(func() { _ = reader.Close() })
	close(drained)
}

func (c *command) closeReader() {
	c.closing.Do(func() {
		_ = c.reader.SetReadDeadline(time.Now())
		_ = c.reader.Close()
	})
}

func (c *command) hasEnded(stop <-chan struct{}) bool {
	timer := time.NewTimer(maxOutputWait)
	defer timer.Stop()
	select {
	case <-c.drained:
		return true
	case <-stop:
	case <-timer.C:
	}
	return false
}

func (c *command) wait() outcome {
	err := c.process.Wait()
	hasEnded := c.hasEnded(c.alive.Done())
	wasStopped := c.alive.Err() != nil
	if wasStopped {
		c.watcher.killAll()
	}
	c.watcher.finish()
	if wasStopped {
		c.closeReader()
		hasEnded = c.hasEnded(nil)
	}
	return newOutcome(c.process.ProcessState, err, wasStopped, !hasEnded)
}
