package loop

import (
	"context"
	"time"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type ProviderName string

type Provider interface {
	Models(context.Context) ([]session.ModelID, error)
	Model(context.Context, ModelChoice) (Model, error)
	Usage(context.Context) []AccountUsage
}

type ModelChoice struct {
	ID     session.ModelID
	Effort Effort
}

type Effort string

type AccountName string

type AccountUsage struct {
	Account AccountName
	Windows []UsageWindow
	Problem error
}

type UsageWindow struct {
	Name         string
	UsedPercent  float64
	RemainingUSD float64
	ResetsAt     time.Time
}
