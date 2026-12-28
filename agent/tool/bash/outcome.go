package bash

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

type status string

const (
	running   status = "running"
	stopping  status = "stopping"
	completed status = "completed"
	killed    status = "killed"
	failed    status = "failed"
)

type outcome struct {
	status status
	detail string
	marker string
}

const leftProcess = "exit code: 0; a process it left behind held its output open, which is no longer read"

func newOutcome(state *os.ProcessState, err error, wasStopped bool) outcome {
	if state == nil {
		return {status: failed, detail: err.Error(), marker: fmt.Sprintf("\n[failed: %s]", err)}
	}
	exit := state.Sys().(syscall.WaitStatus)
	switch {
	case exit.Signaled():
		return {status: killed, detail: "signal: " + exit.Signal().String(), marker: fmt.Sprintf("\n[killed by signal: %s]", exit.Signal())}
	case wasStopped:
		return {status: killed, detail: "killed before exit"}
	case errors.Is(err, exec.ErrWaitDelay):
		return {status: completed, detail: leftProcess}
	case exit.ExitStatus() != 0:
		return {status: completed, detail: fmt.Sprintf("exit code: %d", exit.ExitStatus()), marker: fmt.Sprintf("\n[exit code: %d]", exit.ExitStatus())}
	}
	return {status: completed, detail: "exit code: 0"}
}

func (o outcome) statusLine() string {
	if o.detail == "" {
		return fmt.Sprintf("[status: %s]", o.status)
	}
	return fmt.Sprintf("[status: %s, %s]", o.status, o.detail)
}
