package mcp

import (
	"crypto/rand"
	_ "embed"
	"fmt"
	"io"
	"os"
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

func startWatcher(hold *os.File) (*watcher, error) {
	mark := "WHALE_MCP_SERVER_" + rand.Text()
	process := exec.Command("bash", "-p", "-c", watcherScript, "whale-watcher", mark)
	process.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	// Keep the request pipe open if whale dies so the server stays alive to be found.
	process.ExtraFiles = []*os.File{hold}
	pipe, err := process.StdinPipe()
	if err != nil {
		return nil, err
	}
	return {mark: mark, process: process, pipe: pipe}, process.Start()
}

func (w *watcher) watch(group int) {
	fmt.Fprintln(w.pipe, group)
}

func (w *watcher) killAll() {
	w.pipe.Close()
}

func (w *watcher) finish() {
	w.killAll()
	w.process.Wait()
}
