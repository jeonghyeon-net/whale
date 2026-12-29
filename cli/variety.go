package main

import (
	"fmt"
	"math/rand/v2"
	"time"
)

const (
	momentInterval      = 2600 * time.Millisecond
	startupInterval     = 1500 * time.Millisecond
	placeholderInterval = 15 * time.Second
)

func rotating(lines []string, seed uint64, passed, interval time.Duration) string {
	order := rand.New(rand.NewPCG(seed, seed)).Perm(len(lines))
	return lines[order[int(max(passed, 0)/interval)%len(lines)]]
}

func oneOf(lines []string) string { return lines[rand.IntN(len(lines))] }

func sinceEpoch(now time.Time) time.Duration { return time.Duration(now.UnixNano()) }

func placeholdersAt(hour int) []string {
	switch {
	case hour >= 22 || hour < 5:
		return say.placeholderNight
	case hour < 10:
		return say.placeholderMorning
	}
	return say.placeholderDay
}

func runningToolText(worked time.Duration) string {
	return markMascot(say.runningPhrases[int(max(worked, 0)/momentInterval)%len(say.runningPhrases)]) + "… "
}

func finishLine(worked time.Duration) string {
	return markMascot(fmt.Sprintf(say.finish, humanDuration(worked))) + " · " + oneOf(say.finishFlavors)
}
