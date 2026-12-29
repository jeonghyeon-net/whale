package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/jeonghyeon-net/whale/agent/hooks"
)

func runHooks(home, directory string, args []string) error {
	if os.Getenv("WHALE_HOOK_ACTIVE") == "1" {
		return errors.New("hooks are disabled inside a hook")
	}
	if len(args) == 0 {
		args = []string{"status"}
	}
	if len(args) != 1 {
		return errors.New("usage: whale hooks [status|trust|revoke]")
	}
	switch args[0] {
	case "trust":
		if err := hooks.Trust(home, directory); err != nil {
			return err
		}
		fmt.Println("Trusted the current .whale/hooks.json in this directory only.")
	case "revoke":
		if err := hooks.Revoke(home, directory); err != nil {
			return err
		}
		fmt.Println("Revoked project hook trust for this directory.")
	case "status":
		status, err := hooks.Inspect(home, directory)
		if err != nil {
			return err
		}
		switch {
		case status.Trusted:
			fmt.Println("Project hooks: trusted (.whale/hooks.json)")
		case status.ProjectPresent:
			fmt.Println("Project hooks: disabled. Review .whale/hooks.json before running 'whale hooks trust'.")
		}
		if len(status.Events) == 0 {
			fmt.Println("No active hooks (~/.whale/hooks.json)")
		}
		for _, event := range status.Events {
			fmt.Println(event)
		}
	default:
		return errors.New("usage: whale hooks [status|trust|revoke]")
	}
	return nil
}
