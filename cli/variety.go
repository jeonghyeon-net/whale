package main

import (
	"math/rand/v2"
	"time"
)

var placeholderVariants = []string{
	"Tell Whale-chan · ? shortcuts",
	"Talk to Whale-chan · ? shortcuts",
	"Whale-chan is listening · ? shortcuts",
	"Say something to Whale-chan · ? shortcuts",
	"Whisper to Whale-chan · ? shortcuts",
	"Whale-chan is all ears · ? shortcuts",
}

var lateNightPlaceholders = []string{
	"Whale-chan is up late with you · ? shortcuts",
	"Midnight snack? Talk to Whale-chan · ? shortcuts",
	"Don't tell anyone we're still awake · ? shortcuts",
	"One more rice ball before bed? · ? shortcuts",
}

var morningPlaceholders = []string{
	"Morning, Whale-chan is still sleepy · ? shortcuts",
	"Breakfast first, then tell Whale-chan · ? shortcuts",
	"Whale-chan is pretending to be awake · ? shortcuts",
}

func placeholdersAt(hour int) []string {
	switch {
	case hour >= 22 || hour < 5:
		return lateNightPlaceholders
	case hour >= 5 && hour < 10:
		return morningPlaceholders
	default:
		return placeholderVariants
	}
}

var runningPhrases = []string{
	"Nibbling through it… ",
	"Whale-chan is poking at it… ",
	"Snacking while working… ",
	"Whale-chan is on the case… ",
	"Trying her sleepy best… ",
	"Fiddling with it… ",
	"Whale-chan is snooping… ",
}

var subagentThoughts = []string{
	"Pondering…",
	"Mulling it over…",
	"Scheming…",
	"Thinking with rice…",
	"Nibbling ideas…",
	"Staring at the ceiling…",
}

var finishFlavors = []string{
	"",
	" · rice earned",
	" · tail wagging",
	" · wants a snack",
	" · no nap yet",
	" · one rice ball closer",
	" · praise her, maybe",
	" · back to lounging",
	" · suspiciously efficient",
	" · zero naps taken",
	" · did her best",
}

var notificationFlavors = []string{
	"",
	"",
	" · rice earned",
	" · tail wag",
	" · snack time?",
	" · praise her",
}

func randomIntn(n int) int {
	if n <= 0 {
		return 0
	}
	return rand.IntN(n)
}

func pickOne[T any](items []T) T {
	var zero T
	if len(items) == 0 {
		return zero
	}
	return items[randomIntn(len(items))]
}

func shuffled[T any](items []T, seed uint64) []T {
	out := append([]T(nil), items...)
	state := seed ^ 0x9e3779b97f4a7c15
	for i := len(out) - 1; i > 0; i-- {
		state ^= state << 13
		state ^= state >> 7
		state ^= state << 17
		j := int(state % uint64(i+1))
		out[i], out[j] = out[j], out[i]
	}
	return out
}

func runningToolText(worked time.Duration) string {
	if worked < 0 {
		worked = 0
	}
	index := int(worked/(2600*time.Millisecond)) % len(runningPhrases)
	return runningPhrases[index]
}

func finishLine(worked time.Duration) string {
	return "✻ Whale-chan finished in " + worked.Round(time.Second).String() + pickOne(finishFlavors)
}
