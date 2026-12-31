package bash

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"fmt"
	"time"
)

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	arguments, err := parseArguments(data)
	if err := cmp.Or(err, ctx.Err()); err != nil {
		return "", err
	}
	started := t.Jobs.newJob(arguments.Command)
	directory := t.resolve(arguments.Workdir)
	if arguments.RunInBackground {
		return t.Jobs.startInBackground(started, arguments.Command, directory)
	}
	started.readers = 1
	if err := t.Jobs.start(started, arguments.Command, directory); err != nil {
		t.Jobs.drop(started)
		return "", err
	}
	return t.Jobs.await(ctx, started, arguments.timeout())
}

func (j *Jobs) startInBackground(started *job, script, directory string) (string, error) {
	j.keep(started)
	if err := j.start(started, script, directory); err != nil {
		j.drop(started)
		return "", err
	}
	return "started background job " + started.id, nil
}

func (j *Jobs) await(ctx context.Context, started *job, timeout time.Duration) (string, error) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-started.finished:
		return started.result(), nil
	case <-ctx.Done():
		started.stop()
		started.output.closeLog()
		return "", ctx.Err()
	case <-timer.C:
		output := j.moveToBackground(started)
		return fmt.Sprintf("%s[still running after %dms; moved to background job %s]", output, timeout.Milliseconds(), started.id), nil
	}
}
