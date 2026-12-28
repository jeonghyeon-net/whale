package mcp

import "time"

type restartDelay struct {
	length time.Duration
	end    time.Time
}

func (d *restartDelay) remaining() time.Duration {
	return time.Until(d.end).Round(time.Millisecond)
}

func (s *server) noteStart(took time.Duration) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.restart.length = 2*s.restart.length + took
	s.restart.end = time.Now().Add(s.restart.length)
}

func (s *server) noteSuccess() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.restart = {}
}
