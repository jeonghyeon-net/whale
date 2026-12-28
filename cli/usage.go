package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

func showUsage(ctx context.Context, home string) error {
	for _, name := range providerNames() {
		provider, err := openProvider(home, name)
		if err != nil {
			fmt.Printf("%s: %v\n", name, err)
			continue
		}
		for _, usage := range provider.Usage(ctx) {
			fmt.Printf("%s/%s: %s\n", name, usage.Account, describeUsage(usage))
		}
	}
	return nil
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
