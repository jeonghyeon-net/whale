package bash

const noticeShare = 32

func (j *Jobs) start(started *job, script, directory string) error {
	if err := j.addTask(); err != nil {
		return err
	}
	command, err := startCommand(started.alive, script, directory, &started.output)
	if err != nil {
		j.tasks.Done()
		return err
	}
	go func() {
		defer j.tasks.Done()
		j.finish(started, command.wait())
	}()
	return nil
}

func (j *Jobs) addTask() error {
	j.lock.Lock()
	defer j.lock.Unlock()
	if j.alive.Err() != nil {
		return errClosed
	}
	j.tasks.Add(1)
	return nil
}

func (j *Jobs) finish(ended *job, outcome outcome) {
	j.lock.Lock()
	defer j.lock.Unlock()
	ended.finish(outcome)
	j.report(ended)
}

func (j *Jobs) report(ended *job) {
	if ended.isActive() || ended.readers > 0 || j.alive.Err() != nil {
		return
	}
	if !ended.isKnown {
		notice := ended.notice(j.maxOutputBytes / noticeShare)
		j.untold++
		j.tasks.Go(func() { j.tell(notice) })
	}
	ended.isKnown = true
	ended.output.park()
}

func (j *Jobs) tell(notice string) {
	j.notify(notice)
	j.lock.Lock()
	defer j.lock.Unlock()
	j.untold--
}

func (j *Jobs) moveToBackground(moved *job) (output string) {
	j.lock.Lock()
	defer j.lock.Unlock()
	j.kept = append(j.kept, moved)
	output = moved.output.take()
	moved.readers--
	j.report(moved)
	if output != "" {
		output += "\n"
	}
	return output
}
