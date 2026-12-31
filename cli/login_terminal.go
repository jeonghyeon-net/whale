package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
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
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	return login(ctx, showAddress, pastedLines(ctx))
}

func showAddress(address string) {
	fmt.Printf("Open this address and sign in:\n\n%s\n\nIf the browser cannot come back here, paste the address it ends on.\n", address)
	openBrowser(address)
}

func pastedLines(ctx context.Context) <-chan string {
	return pastedLinesFrom(ctx, os.Stdin)
}

func pastedLinesFrom(ctx context.Context, input io.Reader) <-chan string {
	if ctx == nil {
		ctx = context.Background()
	}
	pasted := make(chan string, 1)
	lines := bufio.NewScanner(input)
	lines.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer close(pasted)
		sendLinesContext(ctx, lines, pasted)
	}()
	go func() {
		select {
		case <-ctx.Done():
			cancelRead(input)
		case <-done:
		}
	}()
	return pasted
}

func sendLines(lines *bufio.Scanner, pasted chan<- string) {
	sendLinesContext(context.Background(), lines, pasted)
}

func sendLinesContext(ctx context.Context, lines *bufio.Scanner, pasted chan<- string) {
	lines.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for lines.Scan() {
		if !sendLineContext(ctx, strings.TrimSpace(lines.Text()), pasted) {
			return
		}
	}
	if err := lines.Err(); err != nil && ctx.Err() == nil {
		fmt.Fprintln(os.Stderr, "whale:", err)
	}
}

func sendLine(line string, pasted chan<- string) {
	sendLineContext(context.Background(), line, pasted)
}

func sendLineContext(ctx context.Context, line string, pasted chan<- string) bool {
	if line == "" {
		return true
	}
	select {
	case pasted <- line:
		return true
	case <-ctx.Done():
		return false
	}
}
