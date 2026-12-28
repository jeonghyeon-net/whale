package openai

import "time"

func (r *rotation) add() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.blockedUntil = append(r.blockedUntil, time.Time{})
}
