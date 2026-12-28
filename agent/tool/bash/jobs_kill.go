package bash

import (
	"cmp"
	"fmt"
)

func (j *Jobs) Kill(id, reason string) (string, error) {
	j.lock.Lock()
	defer j.lock.Unlock()
	target, err := j.find(id)
	if err != nil {
		return "", err
	}
	if !target.isActive() {
		return fmt.Sprintf("job %s had already finished %s", id, target.outcome.statusLine()), nil
	}
	target.outcome.status = stopping
	target.reason = cmp.Or(reason, target.reason)
	target.isKnown = true
	target.kill()
	return "requested cancellation of job " + id, nil
}
