package session

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"uuid"
)

const (
	mainFile      fileName = "main" + fileExtension
	fileExtension          = ".jsonl"
)

type Options struct {
	ContextTokens int
	OutputTokens  int
	Summarize     Summarize
}

type Session struct {
	folder       string
	name         fileName
	directory    string
	options      Options
	limits       limits
	log          *log
	mutex        sync.Mutex
	conversation *conversation
	work         *summaryWork
	works        map[*summaryWork]struct{}
	failures     int
	isOverflowed bool
	background   context.Context
	stop         context.CancelFunc
}

func Create(root, directory string, setup Setup, options Options) (*Session, error) {
	folder := filepath.Join(root, uuid.NewV7().String())
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return nil, err
	}
	if err := saveDirectory(root); err != nil {
		return nil, errors.Join(err, os.Remove(folder))
	}
	created, err := create(folder, mainFile, options, record{Start: &start{Directory: directory}}, record{Setup: &setup})
	if err != nil {
		return nil, errors.Join(err, os.Remove(folder))
	}
	return created, nil
}

func Open(path string, options Options) (*Session, error) {
	opened, err := openLog(path, os.O_RDWR)
	if err != nil {
		return nil, err
	}
	return loadSession(opened, options)
}

func (s *Session) ChangeModel(options Options, setup Setup) error {
	limits, err := newLimits(options)
	if err != nil {
		return err
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.options, s.limits = options, limits
	s.forgetLastModel()
	s.conversation.forgetReport()
	return s.configureLocked(setup)
}

func (s *Session) forgetLastModel() {
	if s.work != nil {
		s.work.cancel()
	}
	s.work, s.failures, s.isOverflowed = nil, 0, false
	s.pruneWorks()
}

func (s *Session) HasUnread() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.conversation.unreadUserTokens() > 0
}

func (s *Session) Messages() []Message {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.contextUntil(len(s.conversation.entries)).Messages
}

func (s *Session) Path() string {
	return filepath.Join(s.folder, string(s.name))
}

func (s *Session) Directory() string {
	return s.directory
}

func (s *Session) Close() error {
	s.stop()
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.work != nil {
		<-s.work.done
	}
	for work := range s.works {
		<-work.done
	}
	s.works = nil
	return errors.Join(s.removeIfUnused(), s.log.close())
}

func (s *Session) removeIfUnused() error {
	files, err := os.ReadDir(s.folder)
	isUsed := len(s.conversation.entries)+len(s.conversation.summaries) > 0
	if isUsed || len(files) != 1 {
		return err
	}
	return errors.Join(s.log.waitUntilSaved(), os.Remove(s.Path()), os.Remove(s.folder))
}

func create(folder string, name fileName, options Options, records ...record) (*Session, error) {
	created, err := createLogWith(folder, name, records...)
	if err != nil {
		return nil, err
	}
	loaded, err := loadSession(created, options)
	if err != nil {
		return nil, errors.Join(err, removeIfExists(filepath.Join(folder, string(name))))
	}
	return loaded, nil
}

func createLogWith(folder string, name fileName, records ...record) (*log, error) {
	created, err := createLog(filepath.Join(folder, string(name)))
	if err != nil {
		return nil, err
	}
	for _, one := range records {
		line, encodeError := one.encode()
		_, appendError := created.append(line)
		err = errors.Join(err, encodeError, appendError)
	}
	if err := errors.Join(err, created.waitUntilSaved(), saveDirectory(folder)); err != nil {
		created.close()
		return nil, errors.Join(err, removeIfExists(filepath.Join(folder, string(name))))
	}
	return created, nil
}

func removeIfExists(path string) error {
	err := os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func loadSession(opened *log, options Options) (*Session, error) {
	first, err := readStart(opened.file)
	if err != nil {
		opened.close()
		return nil, err
	}
	loaded, err := load(filepath.Dir(opened.file.Name()), fileName(filepath.Base(opened.file.Name())), opened.size)
	if err != nil {
		opened.close()
		return nil, err
	}
	return newSession(opened, first.Directory, loaded, options)
}

func newSession(opened *log, directory string, history *conversation, options Options) (*Session, error) {
	limits, err := newLimits(options)
	if err != nil {
		opened.close()
		return nil, err
	}
	created := &Session{
		folder:       filepath.Dir(opened.file.Name()),
		name:         fileName(filepath.Base(opened.file.Name())),
		directory:    directory,
		options:      options,
		limits:       limits,
		log:          opened,
		conversation: history,
	}
	created.background, created.stop = context.WithCancel(context.Background())
	return created, nil
}

func saveDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return err
	}
	return errors.Join(directory.Sync(), directory.Close())
}
