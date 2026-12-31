package bash

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
)

var errClosed = errors.New("commands can no longer be started")

type Jobs struct {
	listener       Listener
	maxOutputBytes int
	lock           sync.Mutex
	kept           []*job
	tasks          sync.WaitGroup
	alive          context.Context
	killAll        context.CancelFunc
	steered        chan struct{}
	untold         int
	closing        bool
}

type Listener interface {
	Hear(notice string)
	Rest()
}

func NewJobs() *Jobs {
	created := &Jobs{steered: make(chan struct{})}
	created.alive, created.killAll = context.WithCancel(context.Background())
	return created
}

func (j *Jobs) Serve(listener Listener, maxOutputBytes int) {
	j.lock.Lock()
	defer j.lock.Unlock()
	j.listener, j.maxOutputBytes = listener, maxOutputBytes
}

func (j *Jobs) Close() {
	j.lock.Lock()
	j.closing = true
	j.killAll()
	j.lock.Unlock()
	j.tasks.Wait()
}

func (j *Jobs) AreRunning() bool {
	j.lock.Lock()
	defer j.lock.Unlock()
	return j.untold > 0 || slices.ContainsFunc(j.kept, (*job).isActive)
}

func (j *Jobs) keep(added *job) {
	j.lock.Lock()
	defer j.lock.Unlock()
	j.kept = append(j.kept, added)
}

func (j *Jobs) drop(dropped *job) {
	j.lock.Lock()
	defer j.lock.Unlock()
	dropped.kill()
	j.kept = slices.DeleteFunc(j.kept, func(kept *job) bool { return kept == dropped })
}

func (j *Jobs) find(id string) (*job, error) {
	index := slices.IndexFunc(j.kept, func(kept *job) bool { return kept.id == id })
	if index < 0 {
		return nil, fmt.Errorf("unknown job %s", id)
	}
	return j.kept[index], nil
}
