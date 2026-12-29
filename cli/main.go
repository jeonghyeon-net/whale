package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/jeonghyeon-net/whale/agent/hooks"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, "whale:", err)
		os.Exit(exitCodeOf(err))
	}
}

func exitCodeOf(err error) int {
	if errors.Is(err, errInterrupted) {
		return 130
	}
	return 1
}

func run(ctx context.Context, arguments []string) error {
	home, homeErr := os.UserHomeDir()
	directory, directoryErr := os.Getwd()
	if err := errors.Join(homeErr, directoryErr); err != nil {
		return err
	}
	name := ""
	if len(arguments) > 0 {
		name = arguments[0]
	}
	switch name {
	case "hooks":
		if len(arguments) != 1 {
			return errors.New("usage: whale hooks")
		}
		runner, err := hooks.Load(home, directory)
		if err != nil {
			return err
		}
		if runner == nil {
			fmt.Println("No active hooks (~/.whale/hooks.json)")
			return nil
		}
		for _, event := range []hooks.Event{hooks.SessionStart, hooks.UserPromptSubmit, hooks.PreToolUse, hooks.PostToolUse, hooks.PostToolUseFailure, hooks.Stop} {
			if runner.Has(event) {
				fmt.Println(event)
			}
		}
		return nil
	case "login", "models", "usage":
		return runOnce(ctx, home, name, arguments[1:])
	}
	launch, err := readLaunch(home, directory, arguments)
	if err != nil {
		return err
	}
	if isTerminal(os.Stdin) && isTerminal(os.Stdout) {
		return runChat(ctx, launch)
	}
	return runPipe(ctx, launch)
}

func runOnce(ctx context.Context, home, name string, arguments []string) error {
	saved, err := readSettings(home)
	if err := cmp.Or(err, flags{}.applyTo(&saved)); err != nil {
		return err
	}
	if name == "login" {
		return loginInTerminal(ctx, home, arguments)
	}
	return report(ctx, home, name)
}

func report(ctx context.Context, home, name string) error {
	providers, err := openProviders(home)
	if err != nil {
		return err
	}
	asked := launch{options: {Providers: providers}}
	if name == "usage" {
		fmt.Println(asked.describeUsage(ctx))
		return nil
	}
	paths, err := asked.modelPaths(ctx)
	for _, path := range paths {
		fmt.Println(path)
	}
	return err
}
