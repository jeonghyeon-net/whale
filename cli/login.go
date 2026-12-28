package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

type loginProvider interface {
	Login(ctx context.Context, name loop.AccountName, show func(address string), pasted <-chan string) error
}

func login(ctx context.Context, home string, arguments []string) error {
	if len(arguments) != 2 {
		return errors.New("use: whale login <provider> <name for the account>")
	}
	provider, err := openProvider(home, providerName(arguments[0]))
	if err != nil {
		return err
	}
	signIn, canLogin := provider.(loginProvider)
	if !canLogin {
		return fmt.Errorf("%s has no login; put an api_key into ~/.whale/provider/%s.json", arguments[0], arguments[0])
	}
	if err := signIn.Login(ctx, loop.AccountName(arguments[1]), showAddress, readLines()); err != nil {
		return err
	}
	fmt.Println("signed in")
	return nil
}

func showAddress(address string) {
	fmt.Printf("Open this address and sign in:\n\n%s\n\nIf the browser cannot come back here, paste the address it ends on.\n", address)
}
