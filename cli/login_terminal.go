package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

type terminalGuide struct{}

func loginInTerminal(ctx context.Context, home string, arguments []string) error {
	if len(arguments) != 2 {
		return errors.New("use: whale login <provider> <name for the account>")
	}
	asked := login{home: home, provider: loop.ProviderName(arguments[0]), account: loop.AccountName(arguments[1])}
	if err := checkProviderName(asked.provider); err != nil {
		return err
	}
	if _, err := asked.run(ctx, nil, terminalGuide{}); err != nil {
		return err
	}
	fmt.Println("signed in")
	return nil
}

func (terminalGuide) askKey(_ context.Context, provider loop.ProviderName) (string, error) {
	fmt.Printf("API key of %s: ", provider)
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	key := strings.TrimSpace(line)
	if key != "" {
		err = nil
	}
	return key, err
}

func (terminalGuide) signIn(ctx context.Context, login func(ctx context.Context, show func(address string), pasted <-chan string) error) error {
	return login(ctx, showAddress, pastedLines())
}

func showAddress(address string) {
	fmt.Printf("Open this address and sign in:\n\n%s\n\nIf the browser cannot come back here, paste the address it ends on.\n", address)
	openBrowser(address)
}

func pastedLines() <-chan string {
	pasted := make(chan string)
	go sendLines(bufio.NewScanner(os.Stdin), pasted)
	return pasted
}

func sendLines(lines *bufio.Scanner, pasted chan<- string) {
	for lines.Scan() {
		sendLine(strings.TrimSpace(lines.Text()), pasted)
	}
}

func sendLine(line string, pasted chan<- string) {
	if line != "" {
		pasted <- line
	}
}
