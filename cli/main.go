package main

import (
	"context"
	"errors"
	"fmt"
	"os"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, "whale:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, arguments []string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	name := ""
	if len(arguments) > 0 {
		name = arguments[0]
	}
	switch name {
	case "login":
		return login(ctx, home, arguments[1:])
	case "models":
		return showModels(ctx, home)
	case "usage":
		return showUsage(ctx, home)
	}
	return chat(ctx, home, arguments)
}
