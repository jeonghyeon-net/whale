package opencode

import (
	"errors"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

type usageAnswer struct {
	Usage struct {
		Rolling *usageMeter `json:"rolling"`
		Weekly  *usageMeter `json:"weekly"`
		Monthly *usageMeter `json:"monthly"`
	} `json:"usage"`
}

type usageMeter struct {
	Status   usageStatus `json:"status"`
	Percent  float64     `json:"percent"`
	ResetsAt time.Time   `json:"resetsAt"`
}

type usageStatus string

const usageRateLimited usageStatus = "rate-limited"

func (a usageAnswer) check() error {
	if a.Usage.Rolling == nil || a.Usage.Weekly == nil || a.Usage.Monthly == nil {
		return errors.New("the answer lacks the rolling, weekly or monthly usage")
	}
	return nil
}

func (a usageAnswer) windows() []loop.UsageWindow {
	return {a.Usage.Rolling.window("5-hour"), a.Usage.Weekly.window("weekly"), a.Usage.Monthly.window("monthly")}
}

func (m usageMeter) window(name string) loop.UsageWindow {
	return {Name: name, UsedPercent: m.Percent, ResetsAt: m.ResetsAt}
}

func (a usageAnswer) limitedFor() time.Duration {
	return max(a.Usage.Rolling.limitedFor(), a.Usage.Weekly.limitedFor(), a.Usage.Monthly.limitedFor())
}

func (m usageMeter) limitedFor() time.Duration {
	if m.Status != usageRateLimited {
		return 0
	}
	return max(0, time.Until(m.ResetsAt))
}
