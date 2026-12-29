package main

import (
	"fmt"
	"time"
)

func humanDuration(duration time.Duration) string {
	seconds := int(duration.Round(time.Second).Seconds())
	switch {
	case seconds < 60:
		return fmt.Sprintf(say.durationSeconds, seconds)
	case seconds >= 60*60 && seconds/60%60 == 0:
		return fmt.Sprintf(say.durationHours, seconds/3600)
	case seconds >= 60*60:
		return fmt.Sprintf(say.durationHourMin, seconds/3600, seconds/60%60)
	case seconds%60 == 0:
		return fmt.Sprintf(say.durationMinutes, seconds/60)
	}
	return fmt.Sprintf(say.durationMinSec, seconds/60, seconds%60)
}

func formatSessionTime(when time.Time) string { return when.In(zone).Format("01-02 15:04") }
