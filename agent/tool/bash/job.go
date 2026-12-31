package bash

import (
	"cmp"
	"context"
	"fmt"
	"math/rand/v2"
	"strings"
)

type job struct {
	id       string
	label    string
	alive    context.Context
	kill     context.CancelFunc
	output   output
	finished chan struct{}
	outcome  outcome
	reason   string
	steered  <-chan struct{}
	readers  int
	isKnown  bool
}

const labelShare = 512

func (j *Jobs) newJob(script string) *job {
	j.lock.Lock()
	defer j.lock.Unlock()
	created := &job{
		id:       fmt.Sprintf("bash-%016x", rand.Uint64()),
		label:    shortLabel(script, j.maxOutputBytes/labelShare),
		output:   {maxShown: j.maxOutputBytes},
		finished: make(chan struct{}),
		steered:  j.steered,
		outcome:  {status: running},
	}
	created.alive, created.kill = context.WithCancel(j.alive)
	return created
}

func shortLabel(script string, maxBytes int) string {
	label, _, hasMore := strings.Cut(strings.TrimSpace(script), "\n")
	if len(label) > maxBytes {
		label, hasMore = strings.ToValidUTF8(label[:maxBytes], ""), true
	}
	if hasMore {
		return label + "…"
	}
	return strings.Clone(label)
}

func (j *job) isActive() bool {
	return j.outcome.status == running || j.outcome.status == stopping
}

func (j *job) finish(outcome outcome) {
	j.output.close()
	if outcome.status == killed && j.reason != "" {
		outcome.detail += "; " + j.reason
	}
	j.outcome = outcome
	j.kill()
	close(j.finished)
}

func (j *job) stop() {
	j.kill()
	<-j.finished
}

func (j *job) result() string {
	result := cmp.Or(j.output.take(), "(no output)") + j.outcome.marker
	j.output.closeLog()
	return result
}
