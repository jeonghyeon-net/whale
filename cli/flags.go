package main

import (
	"cmp"
	"flag"
	"os"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

const usage = `whale [-m provider/model] [-e effort] [-c] [-r] [-lang code] [-tz zone] [--context-tokens N] [--output-tokens N] [message]
whale models | usage | login <provider> <account>
whale hooks [status|trust|revoke]

`

type flags struct {
	model       modelChoice
	isContinued bool
	isResuming  bool
	language    string
	timezone    string
	limits      tokenBudgetSettings
	message     string
}

func readFlags(arguments []string) flags {
	var read flags
	set := flag.NewFlagSet("whale", flag.ExitOnError)
	set.StringVar(&read.model.Model, "m", "", "`provider/model` to use")
	effort := set.String("e", "", "reasoning `effort`")
	set.BoolVar(&read.isContinued, "c", false, "continue the last session of this directory")
	set.BoolVar(&read.isResuming, "r", false, "choose a session to resume")
	set.StringVar(&read.language, "lang", "", "language: en, ko, ja, zh-Hans, zh-Hant")
	set.StringVar(&read.timezone, "tz", "", "timezone name, for example Asia/Seoul")
	set.IntVar(&read.limits.ContextTokens, "context-tokens", 0, "context token budget (capped by model support)")
	set.IntVar(&read.limits.OutputTokens, "output-tokens", 0, "maximum output tokens per reply (capped by model support)")
	set.Usage = func() {
		os.Stderr.WriteString(usage)
		set.PrintDefaults()
	}
	set.Parse(arguments)
	read.model.Effort, read.message = loop.Effort(*effort), strings.Join(set.Args(), " ")
	return read
}

func (f flags) applyTo(saved *settings) error {
	saved.Limits.ContextTokens = cmp.Or(f.limits.ContextTokens, saved.Limits.ContextTokens)
	saved.Limits.OutputTokens = cmp.Or(f.limits.OutputTokens, saved.Limits.OutputTokens)
	return cmp.Or(
		chooseLanguage(cmp.Or(f.language, os.Getenv("WHALE_LANG"), saved.Language)),
		chooseTimezone(cmp.Or(f.timezone, os.Getenv("WHALE_TZ"), saved.Timezone)),
	)
}
