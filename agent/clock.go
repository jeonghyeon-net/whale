package agent

import (
	"fmt"
	"time"
)

const clockInterval = 10 * time.Minute

type clock struct {
	lastReading time.Time
	location    *time.Location
}

func (c *clock) remind() string {
	location := c.location
	if location == nil {
		location = time.Local
	}
	now := time.Now().In(location)
	elapsed := now.Round(0).Sub(c.lastReading.Round(0))
	if elapsed < clockInterval {
		return ""
	}
	since := "unavailable"
	if !c.lastReading.IsZero() {
		since = elapsed.Round(time.Second).String()
	}
	c.lastReading = now
	return fmt.Sprintf("<system-reminder>\nThe time is now %s.\nElapsed since the previous reading: %s.\n</system-reminder>",
		now.Format("Monday 2006-01-02T15:04:05Z07:00 (MST)"), since)
}
