package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
)

var errInterrupted = errors.New("interrupted")

type interruptedError struct{ cause error }

func interrupt(cause error) error { return interruptedError{cause: cause} }

func (e interruptedError) Error() string {
	if detail := interruptionDetail(e.cause); detail != "" {
		return errInterrupted.Error() + ": " + detail
	}
	return errInterrupted.Error()
}

func (e interruptedError) Unwrap() error { return e.cause }

func (e interruptedError) Is(target error) bool { return target == errInterrupted }

func interruptionDetail(err error) string {
	if err == nil {
		return ""
	}
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		var details []string
		for _, one := range joined.Unwrap() {
			if detail := interruptionDetail(one); detail != "" {
				details = append(details, detail)
			}
		}
		return strings.Join(details, "; ")
	}
	if errors.Is(err, context.Canceled) {
		return ""
	}
	return strings.Join(strings.Fields(err.Error()), " ")
}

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
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	var pruneTasks sync.WaitGroup
	launch.pruneTasks = &pruneTasks
	launch.pruneLife = ctx
	defer pruneTasks.Wait()
	message, err := launch.pipedMessageContext(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return interrupt(err)
		}
		return err
	}
	var output pipe
	launch.options.Show = output.show
	lead, err := launch.open(ctx, launch.options)
	if err != nil {
		if ctx.Err() != nil {
			return interrupt(err)
		}
		return err
	}
	for _, problem := range lead.Problems() {
		fmt.Fprintln(os.Stderr, problem)
	}
	lead.Send({Text: message})
	ticker := time.NewTicker(frameInterval)
	defer ticker.Stop()
	for lead.IsAnyoneBusy() && ctx.Err() == nil {
		select {
		case <-ctx.Done():
			goto closed
		case <-ticker.C:
		}
	}
closed:
	closeErr := lead.Close()
	if ctx.Err() != nil {
		return interrupt(closeErr)
	}
	if closeErr != nil {
		return errors.Join(output.failure, closeErr)
	}
	return output.failure
}

func (l launch) pipedMessage() (string, error) {
	return l.pipedMessageContext(context.Background())
}

func (l launch) pipedMessageContext(ctx context.Context) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	var piped []byte
	var err error
	if !isTerminal(os.Stdin) {
		notice := time.AfterFunc(noticeableWait, warnAboutOpenInput)
		piped, err = readPipedInput(ctx, os.Stdin)
		notice.Stop()
	}
	message := strings.TrimSpace(l.firstMessage + "\n\n" + string(piped))
	if message == "" && ctx.Err() == nil {
		err = errors.Join(err, errors.New("there is nothing to do; give a message"))
	}
	if ctx.Err() != nil && err == nil {
		err = ctx.Err()
	}
	return message, err
}

const maxPipedBytes = 16 << 20

func readPipedInput(ctx context.Context, input io.Reader) ([]byte, error) {
	return readPipedInputLimit(ctx, input, maxPipedBytes)
}

func readPipedInputLimit(ctx context.Context, input io.Reader, limit int64) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	type result struct {
		data []byte
		err  error
	}
	done := make(chan result, 1)
	go func() {
		data, err := io.ReadAll(io.LimitReader(input, limit+1))
		if err == nil && int64(len(data)) > limit {
			err = fmt.Errorf("piped input exceeds %d bytes", limit)
		}
		done <- result{data: data, err: err}
	}()
	select {
	case <-ctx.Done():
		cancelRead(input)
		timer := time.NewTimer(canceledReadWait)
		defer timer.Stop()
		select {
		case <-done:
		case <-timer.C:
		}
		return nil, ctx.Err()
	case one := <-done:
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return one.data, one.err
	}
}

const canceledReadWait = 100 * time.Millisecond

func cancelRead(input io.Reader) {
	type deadliner interface{ SetReadDeadline(time.Time) error }
	if input, ok := input.(deadliner); ok {
		if err := input.SetReadDeadline(time.Now()); err == nil {
			return
		}
	}
	if closer, ok := input.(io.Closer); ok {
		_ = closer.Close()
	}
}

const noticeableWait = time.Second

func warnAboutOpenInput() {
	fmt.Fprintln(os.Stderr, "whale: waiting for the end of the piped input; add </dev/null if there is none")
}

func (p *pipe) show(from agent.Name, event loop.Event) {
	switch event := event.(type) {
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
