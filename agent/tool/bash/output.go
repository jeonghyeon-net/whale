package bash

import (
	"bytes"
	"fmt"
	"sync"
	"unicode/utf8"
)

type output struct {
	lock     sync.Mutex
	maxShown int
	recent   []byte
	total    int
	read     int
	parked   int
	log      outputLog
	isClosed bool
}

func (o *output) Write(data []byte) (int, error) {
	o.lock.Lock()
	defer o.lock.Unlock()
	if o.isClosed {
		return len(data), nil
	}
	o.recent = append(o.recent, data...)
	o.total += len(data)
	if o.total > o.maxShown {
		o.save(data)
	}
	if len(o.recent) > 2*o.maxShown {
		kept := copy(o.recent, o.recent[len(o.recent)-o.maxShown:])
		o.recent = o.recent[:kept]
	}
	return len(data), nil
}

func (o *output) save(data []byte) {
	if o.log.isEmpty() {
		data = o.recent
	}
	o.log.append(data)
}

func (o *output) close() {
	o.lock.Lock()
	defer o.lock.Unlock()
	o.isClosed = true
}

func (o *output) closeLog() {
	o.lock.Lock()
	defer o.lock.Unlock()
	o.log.close()
}

func (o *output) take() string {
	o.lock.Lock()
	defer o.lock.Unlock()
	text := o.unread()
	o.read = o.total - o.unfinishedBytes()
	if o.isClosed {
		o.recent, o.parked = nil, 0
	}
	return text
}

func (o *output) peek() string {
	o.lock.Lock()
	defer o.lock.Unlock()
	return o.unread()
}

func (o *output) park() {
	o.lock.Lock()
	defer o.lock.Unlock()
	if o.log.isEmpty() && o.total > o.read {
		o.save(nil)
	}
	size := min(o.total-o.read, o.maxShown, len(o.recent))
	end := o.recent[len(o.recent)-size:]
	if size > 0 {
		if o.log.finish(end, o.total) == nil {
			o.recent, o.parked = nil, size
			return
		}
	}
	o.log.close()
	o.recent = bytes.Clone(end)
}

func (o *output) unread() string {
	recent, err := o.recent, error(nil)
	if o.parked > 0 {
		recent, err = o.log.end(o.parked)
	}
	if err != nil {
		return fmt.Sprintf("[%d bytes of output are lost: %s]", o.total-o.read, err)
	}
	recent = recent[:len(recent)-o.unfinishedBytes()]
	size := o.total - o.unfinishedBytes() - o.read
	if size <= min(len(recent), o.maxShown) {
		return string(bytes.TrimRight(recent[len(recent)-size:], "\n"))
	}
	end := lastLines(recent, o.maxShown)
	notice := fmt.Sprintf("[%d bytes of output skipped; only the end is shown. %s]\n", size-len(end), o.log.describe(o.total))
	return notice + string(bytes.TrimRight(bytes.ToValidUTF8(end, nil), "\n"))
}

func lastLines(text []byte, size int) []byte {
	end := text[max(len(text)-size, 0):]
	if _, wholeLines, found := bytes.Cut(end, []byte("\n")); found && len(wholeLines) > size/2 {
		return wholeLines
	}
	return end
}

func (o *output) unfinishedBytes() int {
	if o.isClosed || len(o.recent) == 0 {
		return 0
	}
	start := len(o.recent) - 1
	for start > 0 && !utf8.RuneStart(o.recent[start]) {
		start--
	}
	if utf8.FullRune(o.recent[start:]) {
		return 0
	}
	return len(o.recent) - start
}
