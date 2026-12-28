package openai

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

type codexUsage struct {
	Email   string
	Windows []loop.UsageWindow
}

const codexQuestions = `{"id":1,"method":"initialize","params":{"clientInfo":{"name":"whale","title":"whale","version":"1"}}}
{"method":"initialized"}
{"id":2,"method":"account/read","params":{"refreshToken":false}}
{"id":3,"method":"account/rateLimits/read"}
`

type codexAnswer struct {
	ID     jsontext.Value `json:"id"`
	Result codexResult    `json:"result"`
	Error  codexError     `json:"error"`
}

type codexError struct {
	Message string `json:"message"`
}

type codexResult struct {
	Account    codexAccount `json:"account"`
	RateLimits codexLimits  `json:"rateLimits"`
}

type codexAccount struct {
	Email string `json:"email"`
}

type codexLimits struct {
	Primary   *codexWindow `json:"primary"`
	Secondary *codexWindow `json:"secondary"`
}

type codexWindow struct {
	UsedPercent float64 `json:"usedPercent"`
	Minutes     int     `json:"windowDurationMins"`
	ResetsAt    int64   `json:"resetsAt"`
}

func readCodexUsage(ctx context.Context) (codexUsage, error) {
	ctx, stop := context.WithTimeout(ctx, defaultMaxSilence)
	defer stop()
	command := exec.CommandContext(ctx, "codex", "app-server")
	input, inputErr := command.StdinPipe()
	output, outputErr := command.StdoutPipe()
	if err := errors.Join(inputErr, outputErr); err != nil {
		return {}, err
	}
	if err := command.Start(); err != nil {
		return {}, err
	}
	defer command.Wait()
	defer stop()
	io.WriteString(input, codexQuestions)
	return readCodexAnswers(jsontext.NewDecoder(output, acceptSloppyJSON))
}

func readCodexAnswers(answers *jsontext.Decoder) (usage codexUsage, err error) {
	for missing := 2; err == nil && missing > 0; {
		var answer codexAnswer
		err = errors.Join(json.UnmarshalDecode(answers, &answer), answer.failure())
		if usage.accept(answer) {
			missing--
		}
	}
	return usage, err
}

func (u *codexUsage) accept(answer codexAnswer) (isWanted bool) {
	switch string(answer.ID) {
	case "2":
		u.Email = answer.Result.Account.Email
	case "3":
		u.Windows = answer.Result.RateLimits.windows()
	default:
		return false
	}
	return true
}

func (a codexAnswer) failure() error {
	if a.Error.Message == "" {
		return nil
	}
	return errors.New("codex: " + a.Error.Message)
}

func (l codexLimits) windows() []loop.UsageWindow {
	var windows []loop.UsageWindow
	for _, window := range []*codexWindow{l.Primary, l.Secondary} {
		windows = append(windows, window.describe()...)
	}
	return windows
}

func (w *codexWindow) describe() []loop.UsageWindow {
	if w == nil {
		return nil
	}
	length := time.Duration(w.Minutes) * time.Minute
	name := fmt.Sprintf("%.0f-hour", length.Hours())
	if length > 24*time.Hour {
		name = fmt.Sprintf("%.0f-day", length.Hours()/24)
	}
	return {{Name: name, UsedPercent: w.UsedPercent, ResetsAt: time.Unix(w.ResetsAt, 0)}}
}
