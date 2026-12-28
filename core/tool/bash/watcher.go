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
}

func startWatcher() (*watcher, error) {
	mark := "WHALE_COMMAND_" + rand.Text()
	process := exec.Command("bash", "-p", "-c", watcherScript, "whale-watcher", mark)
	process.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	pipe, err := process.StdinPipe()
	if err != nil {
		return nil, err
	}
	return {mark: mark, process: process, pipe: pipe}, process.Start()
}

func (w *watcher) watch(group int) {
	fmt.Fprintln(w.pipe, group)
}

func (w *watcher) killAll() error {
	return w.pipe.Close()
}

func (w *watcher) finish() {
	fmt.Fprintln(w.pipe, "finished")
	w.pipe.Close()
	w.process.Wait()
}
