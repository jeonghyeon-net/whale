package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
)

var errInterrupted = errors.New("interrupted")

type pipe struct {
	isMidLine bool
	failure   error
}

func runPipe(ctx context.Context, launch launch) error {
	if launch.isResuming {
		return errors.New(say.errResumeTerminal)
	}
	if launch.options.Route.Model == "" {
		return errors.New("choose a model with -m <provider>/<model>; `whale models` lists them")
	}
	message, err := launch.pipedMessage()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	var output pipe
	launch.options.Show = output.show
	lead, err := launch.open(ctx, launch.options)
	if err != nil {
		return err
	}
	for _, problem := range lead.Problems() {
		fmt.Fprintln(os.Stderr, problem)
	}
	lead.Send({Text: message})
	for lead.IsAnyoneBusy() && ctx.Err() == nil {
		time.Sleep(frameInterval)
	}
	if err := lead.Close(); ctx.Err() != nil {
		return errors.Join(errInterrupted, err)
	}
	return output.failure
}

func (l launch) pipedMessage() (string, error) {
	var piped []byte
	var err error
	if !isTerminal(os.Stdin) {
		notice := time.AfterFunc(noticeableWait, warnAboutOpenInput)
		piped, err = io.ReadAll(os.Stdin)
		notice.Stop()
	}
	message := strings.TrimSpace(l.firstMessage + "\n\n" + string(piped))
	if message == "" {
		err = errors.Join(err, errors.New("there is nothing to do; give a message"))
	}
	return message, err
}

const noticeableWait = time.Second

func warnAboutOpenInput() {
	fmt.Fprintln(os.Stderr, "whale: waiting for the end of the piped input; add </dev/null if there is none")
}

func (p *pipe) show(from agent.Name, event loop.Event) {
	switch event := event.(type) {
	case loop.HookFailed:
		fmt.Fprintf(os.Stderr, "%s: %v\n", from, event.Err)
	case loop.ToolStarted:
		p.endLine()
		fmt.Fprintf(os.Stderr, "%s: %s %s\n", from, event.Call.Name, shorten(describeCall(event.Call), 200))
	case loop.Retrying:
		fmt.Fprintf(os.Stderr, "%s: retrying in %s: %v\n", from, event.After.Round(time.Second), event.Cause)
	case loop.Shown:
		p.restart(from, event.Restarted)
		p.write(from, event.Text)
	case loop.TurnFinished:
		p.finish(from, event.Err)
	}
}

func (p *pipe) finish(from agent.Name, err error) {
	if from == agent.LeadName {
		p.endLine()
		p.failure = err
	}
}

func (p *pipe) restart(from agent.Name, isRestarted bool) {
	if from == agent.LeadName && isRestarted && p.isMidLine {
		p.endLine()
		fmt.Fprintln(os.Stderr, "whale: the answer was cut off; it starts again")
	}
}

func (p *pipe) write(from agent.Name, text string) {
	if from != agent.LeadName || text == "" {
		return
	}
	os.Stdout.WriteString(text)
	p.isMidLine = !strings.HasSuffix(text, "\n")
}

func (p *pipe) endLine() {
	if p.isMidLine {
		os.Stdout.WriteString("\n")
	}
	p.isMidLine = false
}
