package ollama

import "github.com/jeonghyeon-net/whale/agent/loop"

import "time"

type balance struct {
	Included  includedBalance  `json:"included"`
	Purchased purchasedBalance `json:"purchased"`
}

type includedBalance struct {
	BalanceUSD   float64       `json:"balance_usd"`
	AllowanceUSD float64       `json:"allowance_usd"`
	Period       balancePeriod `json:"period"`
	Session      *planWindow   `json:"session"`
	Weekly       *planWindow   `json:"weekly"`
}

type balancePeriod struct {
	Until time.Time `json:"until"`
}

type planWindow struct {
	RemainingPercent float64   `json:"remaining_percent"`
	ResetsAt         time.Time `json:"resets_at"`
}

type purchasedBalance struct {
	BalanceUSD float64 `json:"balance_usd"`
}

func (b balance) windows() []loop.UsageWindow {
	windows := b.Included.windows()
	if b.Purchased.BalanceUSD > 0 {
		windows = append(windows, {Name: "purchased", RemainingUSD: b.Purchased.BalanceUSD})
	}
	return windows
}

func (b includedBalance) windows() []loop.UsageWindow {
	var windows []loop.UsageWindow
	if b.AllowanceUSD > 0 {
		used := 100 - 100*b.BalanceUSD/b.AllowanceUSD
		windows = append(windows, {Name: "included", UsedPercent: used, RemainingUSD: b.BalanceUSD, ResetsAt: b.Period.Until})
	}
	if b.Session != nil {
		windows = append(windows, b.Session.named("session"))
	}
	if b.Weekly != nil {
		windows = append(windows, b.Weekly.named("weekly"))
	}
	return windows
}

func (w planWindow) named(name string) loop.UsageWindow {
	return {Name: name, UsedPercent: 100 - w.RemainingPercent, ResetsAt: w.ResetsAt}
}
