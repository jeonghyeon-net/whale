package mcp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

const maxOutputWait = time.Second

type process struct {
	command     *exec.Cmd
	input       io.WriteCloser
	outbox      outbox
	errorOutput recentText
	watcher     *watcher
	alive       context.Context
	end         context.CancelCauseFunc
	mutex       sync.Mutex
	questions   map[requestID]question
}

type question struct {
	answer chan message
	alive  func()
}

func startProcess(lifetime context.Context, settings serverSettings, place place) (transport, error) {
	input, output, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	watcher, err := startWatcher(output)
	if err != nil {
		input.Close()
		output.Close()
		return nil, err
	}
	started := &process{watcher: watcher, questions: map[requestID]question{}, outbox: {filled: make(chan struct{}, 1)}, errorOutput: {maxBytes: place.maxOutputBytes}}
	started.alive, started.end = context.WithCancelCause(lifetime)
	started.input = output
	started.command = newCommand(settings, place.directory)
	started.command.Env = append(started.command.Env, watcher.mark+"=1")
	started.command.Stdin = input
	started.command.Stdout = &lineSplitter{handle: started.receive, fail: started.end}
	started.command.Stderr = &started.errorOutput
	err = started.command.Start()
	input.Close()
	if err != nil {
		output.Close()
		watcher.finish()
		return nil, err
	}
	watcher.watch(started.command.Process.Pid)
	go started.writeInput()
	go started.waitForExit()
	return started, nil
}

func newCommand(settings serverSettings, directory string) *exec.Cmd {
	command := exec.Command(string(settings.Command))
	for _, argument := range settings.Arguments {
		command.Args = append(command.Args, string(argument))
	}
	command.Dir = string(settings.Directory)
	if !filepath.IsAbs(command.Dir) {
		command.Dir = filepath.Join(directory, command.Dir)
	}
	command.Env = command.Environ()
	for name, value := range settings.Environment {
		command.Env = append(command.Env, name+"="+string(value))
	}
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	command.WaitDelay = maxOutputWait
	return command
}

func (p *process) life() context.Context { return p.alive }

func (p *process) waitForExit() {
	p.command.Wait()
	p.end(fmt.Errorf("the server stopped (%s)%s", p.command.ProcessState, p.errorOutput.quote()))
}

func (p *process) close() {
	p.end(errClosed)
	// Stop the watcher while the server is alive so it can find every descendant.
	p.watcher.finish()
	p.input.Close()
}

func (p *process) writeInput() {
	var err error
	for err == nil && p.outbox.wait(p.alive) {
		_, err = p.input.Write(p.outbox.take())
	}
	p.watcher.killAll()
}

func (p *process) send(line []byte) {
	if !p.outbox.add(line) {
		p.end(errors.New("the server does not read its input"))
	}
}
