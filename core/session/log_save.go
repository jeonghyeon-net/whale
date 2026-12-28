package session

import "fmt"

func (l *log) saveInBackground() {
	if !l.isSaving {
		l.isSaving = true
		go l.save()
	}
}

func (l *log) save() {
	for target, isNeeded := l.nextSave(); isNeeded; target, isNeeded = l.nextSave() {
		l.finishSave(target, l.file.Sync())
	}
}

func (l *log) nextSave() (target int64, isNeeded bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if l.failure == nil && l.savedSize < l.size {
		return l.size, true
	}
	l.isSaving = false
	l.settled.Broadcast()
	return 0, false
}

func (l *log) finishSave(target int64, err error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if err != nil {
		l.failure = fmt.Errorf("the disk did not save the session log; open it again: %w", err)
		return
	}
	l.savedSize = target
}

func (l *log) waitUntilSaved() error {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	for l.isSaving {
		l.settled.Wait()
	}
	return l.failure
}
