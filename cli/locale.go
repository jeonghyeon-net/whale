package main

import (
	"fmt"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type locale struct {
	active                    string
	activeMoments             []string
	answerSkipped             string
	busyCleaning              string
	busyStarting              string
	busySigningIn             string
	busySummarizing           string
	busyLoadingModels         string
	busyChangingModel         string
	busyRunningCommand        string
	busyCopying               string
	busyAsking                string
	changeAdded               string
	changeRemoved             string
	changeBoth                string
	cleanUsage                string
	cleanAllEmpty             string
	cleanAllDone              string
	cleanEmpty                string
	cleanDone                 string
	cleanScopeAll             string
	cleanScopeHere            string
	clipboardNoImage          string
	clipboardReadFailed       string
	clipboardMissing          string
	clipboardWriteFailed      string
	clipboardEmpty            string
	clipboardNoImageModel     string
	compactBusy               string
	durationSeconds           string
	durationMinutes           string
	durationMinSec            string
	errNoModel                string
	errUnknownCommand         string
	errStillBusy              string
	errNoAnswer               string
	errNoSession              string
	errResumeTerminal         string
	exitCode                  string
	feedInterrupted           string
	feedRetry                 string
	feedAnswerRestarts        string
	finish                    string
	finishFlavors             []string
	footerLeaving             string
	footerShowing             string
	footerJobs                string
	footerGoal                string
	footerCache               string
	footerCtx                 string
	forkCreated               string
	forkFailed                string
	forkFinished              string
	forkRunning               string
	forkCancelUsage           string
	forkCanceling             string
	forkNotFound              string
	forkNone                  string
	forkList                  string
	forkUsage                 string
	goalEditUsage             string
	helpSkill                 string
	inTime                    string
	jobDetailSignal           string
	jobDetailKilledBeforeExit string
	jobDetailLeftProcess      string
	jobExit                   string
	keyHelp                   string
	loginNoLogin              string
	loginNoKey                string
	usageUsed                 string
	usageLeft                 string
	usageUntil                string
	mascot                    string
	mcpReloaded               string
	noteCopied                string
	noteSummarized            string
	noteNoModels              string
	noteNowUsing              string
	noteNoEfforts             string
	noticeAgent               string
	noticeJob                 string
	notifFinishedQuick        string
	notifFinished             string
	notifHelp                 string
	notifFlavors              []string
	pickerSession             string
	pickerHintMulti           string
	pickerHintConfirm         string
	pickerHintText            string
	pickerHintFilter          string
	pickerModel               string
	pickerEffort              string
	pickerSearchPrompts       string
	pickerProvider            string
	pickerAccountName         string
	pickerApiKey              string
	placeholderQueued         string
	placeholderDay            []string
	placeholderNight          []string
	placeholderMorning        []string
	progressSuffix            string
	questionAnswered          string
	rangeLines                string
	rangeFrom                 string
	resultRead                string
	resultFoundFiles          string
	resultFoundLines          string
	resultSearch              string
	resultFetched             string
	resultSkill               string
	resultWaited              string
	resultBackground          string
	resultError               string
	resultWritten             string
	resultNoOutput            string
	resultMore                string
	resultExpandInline        string
	resultExpand              string
	runningPhrases            []string
	signInPage                string
	signInPageTitle           string
	signedIn                  string
	startup                   string
	startupMoments            []string
	stoppedIt                 string
	stopped                   string
	subagentThoughts          []string
	subagentRetrying          string
	durationHours             string
	changedFiles              string
	patchActions              map[string]string
	pickerHintName            string
	usageWindows              map[string]string
	goalNone                  string
	goalStatus                string
	goalPhases                map[string]string
	jobsNone                  string
	listStates                map[string]string
	waitHelpers               string
	durationHourMin           string

	lines, files, sessions, directories counted

	commands    map[string]string
	tools       map[session.ToolName]string
	agentStates map[string]string
	jobStates   map[string]string
}

type counted struct{ one, many string }

func (c counted) of(count int) string {
	if count == 1 {
		return fmt.Sprintf(c.one, count)
	}
	return fmt.Sprintf(c.many, count)
}

var locales = map[language]*locale{"en": &english, "ko": &korean, "ja": &japanese, "zh-Hans": &simplifiedChinese, "zh-Hant": &traditionalChinese}

var say = &english
