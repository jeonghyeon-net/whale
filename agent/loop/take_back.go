package loop

import "slices"

func (a *Agent) TakeBack() (hasTaken bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	kept := 0
	if a.isReading {
		kept = 1
	}
	before := len(a.inbox)
	unread := slices.DeleteFunc(slices.Clone(a.inbox[kept:]), func(one input) bool { return one.isFromUser })
	a.inbox = append(slices.Clone(a.inbox[:kept]), unread...)
	return len(a.inbox) < before
}
