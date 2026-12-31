package bash

import (
	"crypto/rand"
	_ "embed"
	"fmt"
	"io"
	"os/exec"
	"syscall"
)

//go:embed watcher.sh
var watcherScript string

type watcher struct {
	mark    string
	process *exec.Cmd
	pipe    io.WriteCloser
	ready   chan struct{}
}

func startWatcher() (*watcher, error) {
	mark := "WHALE_COMMAND_" + rand.Text()
	process := exec.Command("bash", "-p", "-c", watcherScript, "whale-watcher", mark)
	process.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	pipe, err := process.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := process.Start(); err != nil {
		pipe.Close()
		return nil, err
	}
	return &watcher{mark: mark, process: process, pipe: pipe, ready: make(chan struct{})}, nil
}

func (w *watcher) watch(group int) {
	fmt.Fprintln(w.pipe, group)
	close(w.ready)
}

func (w *watcher) killAll() error {
	// CommandContext can call Cancel before Start returns. Send the group
	// before closing the pipe, since EOF tells the watcher to start killing.
	<-w.ready
	return w.pipe.Close()
}

func (w *watcher) finish() {
	fmt.Fprintln(w.pipe, "finished")
	w.pipe.Close()
	w.process.Wait()
}
