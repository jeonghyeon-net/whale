package session

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"syscall"
)

var ErrInUse = errors.New("the session is open somewhere else")

// InUse probes the writer lock without opening the log for recovery.
// The result is a snapshot; opening a session still requires its own lock.
func (o Overview) InUse() bool {
	file, err := os.Open(o.Path)
	if err != nil {
		return false
	}
	defer file.Close()
	return syscall.Flock(int(file.Fd()), syscall.LOCK_SH|syscall.LOCK_NB) == syscall.EWOULDBLOCK
}

type log struct {
	file      *os.File
	mutex     sync.Mutex
	settled   *sync.Cond
	size      int64
	savedSize int64
	isSaving  bool
	failure   error
}

func createLog(path string) (*log, error) {
	return openLog(path, os.O_RDWR|os.O_CREATE|os.O_EXCL)
}

func openLog(path string, flags int) (*log, error) {
	file, err := os.OpenFile(path, flags, 0o600)
	if err != nil {
		return nil, err
	}
	opened := &log{file: file}
	opened.settled = sync.NewCond(&opened.mutex)
	if err := opened.prepare(); err != nil {
		file.Close()
		return nil, err
	}
	return opened, nil
}

func (l *log) prepare() error {
	err := syscall.Flock(int(l.file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err == syscall.EWOULDBLOCK {
		return ErrInUse
	}
	if err := errors.Join(err, l.checkStillThere()); err != nil {
		return err
	}
	l.size, err = endOfLastLine(l.file)
	if err != nil {
		return err
	}
	l.savedSize = l.size
	return l.cutBrokenEnd()
}

func (l *log) cutBrokenEnd() error {
	info, err := l.file.Stat()
	if err != nil || info.Size() == l.size {
		return err
	}
	return l.file.Truncate(l.size)
}

func (l *log) checkStillThere() error {
	opened, openedErr := l.file.Stat()
	named, namedErr := os.Stat(l.file.Name())
	if err := errors.Join(openedErr, namedErr); err != nil {
		return err
	}
	if !os.SameFile(opened, named) {
		return fmt.Errorf("%s: %w", l.file.Name(), os.ErrNotExist)
	}
	return nil
}

func (l *log) append(line []byte) (start int64, err error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if l.failure != nil {
		return 0, l.failure
	}
	start = l.size
	if _, err := l.file.WriteAt(line, start); err != nil {
		return 0, l.undoWrite(err)
	}
	l.size += int64(len(line))
	l.saveInBackground()
	return start, nil
}

func (l *log) undoWrite(cause error) error {
	if err := l.file.Truncate(l.size); err != nil {
		l.failure = fmt.Errorf("the session log is damaged; open it again: %w", errors.Join(cause, err))
		return l.failure
	}
	return cause
}

func (l *log) close() error {
	return errors.Join(l.waitUntilSaved(), syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN), l.file.Close())
}
