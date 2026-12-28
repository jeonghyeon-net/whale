package main

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

func (l launch) describeUsage(ctx context.Context) string {
	names := slices.Sorted(maps.Keys(l.options.Providers))
	reports := make([][]string, len(names))
	var asking sync.WaitGroup
	for index, name := range names {
		asking.Go(func() { reports[index] = describeAccounts(name, l.options.Providers[name].Usage(ctx)) })
	}
	asking.Wait()
	return strings.Join(slices.Concat(reports...), "\n")
}

func describeAccounts(provider loop.ProviderName, accounts []loop.AccountUsage) []string {
	var lines []string
	for _, usage := range accounts {
		lines = append(lines, fmt.Sprintf("%s/%s: %s", provider, usage.Account, describeUsage(usage)))
	}
	return lines
}

func describeUsage(usage loop.AccountUsage) string {
	var parts []string
	for _, window := range usage.Windows {
		parts = append(parts, describeWindow(window))
	}
	if usage.Problem != nil {
		parts = append(parts, usage.Problem.Error())
	}
	return strings.Join(parts, ", ")
}

func describeWindow(window loop.UsageWindow) string {
	text := fmt.Sprintf("%s %.0f%% used", window.Name, window.UsedPercent)
	if window.RemainingUSD > 0 {
		text += fmt.Sprintf(" ($%.2f left)", window.RemainingUSD)
	}
	if !window.ResetsAt.IsZero() {
		text += " until " + window.ResetsAt.Local().Format("01-02 15:04")
	}
	return text
}

func (c *chat) showUsage(string) {
	launch := c.launch
	c.inBackground("asking each account", func(ctx context.Context) (report func(), err error) {
		text := launch.describeUsage(ctx)
		return func() { c.feed.note(text) }, nil
	})
}
