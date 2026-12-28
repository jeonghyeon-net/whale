package bash

import (
	"cmp"
	"context"
	"time"
)

func (j *Jobs) Output(ctx context.Context, id string, wait time.Duration) (string, error) {
	read, steered, err := j.startReading(id)
	if err != nil {
		return "", err
	}
	interruption := ""
	if wait > 0 {
		interruption = read.wait(ctx, steered, wait)
	}
	return j.finishReading(ctx, read, interruption)
}

func (j *job) wait(ctx context.Context, steered <-chan struct{}, limit time.Duration) (interruption string) {
	select {
	case <-j.finished:
	case <-ctx.Done():
	case <-time.After(limit):
	case <-steered:
		interruption = "user steered"
	}
	return interruption
}

func (j *Jobs) startReading(id string) (*job, <-chan struct{}, error) {
	j.lock.Lock()
	defer j.lock.Unlock()
	read, err := j.find(id)
	if err != nil {
		return nil, nil, err
	}
	read.readers++
	return read, read.steered, nil
}

func (j *Jobs) finishReading(ctx context.Context, read *job, interruption string) (string, error) {
	j.lock.Lock()
	defer j.lock.Unlock()
	read.readers--
	read.steered = j.steered
	if err := ctx.Err(); err != nil {
		j.report(read)
		return "", err
	}
	outcome := read.outcome
	if read.isActive() {
		outcome.detail = interruption
	} else {
		read.isKnown = true
	}
	return cmp.Or(read.output.take(), "(no new output)") + "\n" + outcome.statusLine(), nil
}

func (j *Jobs) StopWaiting() {
	j.lock.Lock()
	defer j.lock.Unlock()
	close(j.steered)
	j.steered = make(chan struct{})
}

func (j *Jobs) currentSteering() <-chan struct{} {
	j.lock.Lock()
	defer j.lock.Unlock()
	return j.steered
}
