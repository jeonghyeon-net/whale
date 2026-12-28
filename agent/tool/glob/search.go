package glob

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
)

var available = sync.OnceValue(func() bool {
	command := exec.Command("rg", "--version")
	command.Dir = os.TempDir()
	return command.Run() == nil
})

func IsAvailable() bool { return available() }

func (t Tool) search(ctx context.Context, options ...string) (string, error) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	command := exec.CommandContext(ctx, "rg", options...)
	command.Dir = t.Directory
	complaint := beginning{size: t.MaxOutputBytes}
	command.Stderr = &complaint
	output, err := command.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := command.Start(); err != nil {
		return "", err
	}
	found, _ := io.ReadAll(io.LimitReader(output, int64(t.MaxOutputBytes)+1))
	if len(found) > t.MaxOutputBytes {
		stop()
		command.Wait()
		return cut(found[:t.MaxOutputBytes]), nil
	}
	err = errors.Join(command.Wait(), ctx.Err())
	return describe(found, string(complaint.text), err)
}

func cut(found []byte) string {
	complete := found[:bytes.LastIndexByte(found, '\n')+1]
	return strings.ToValidUTF8(string(complete), "�") + "\n[there is more; narrow the pattern or the path to see it]"
}

func describe(found []byte, complaint string, err error) (string, error) {
	text := strings.ToValidUTF8(strings.TrimSpace(string(found)), "�")
	failure, isExit := errors.AsType[*exec.ExitError](err)
	switch {
	case errors.Is(err, context.Canceled):
		return "", err
	case err == nil || isExit && failure.ExitCode() == 1:
		return text, nil
	case isExit && text != "":
		return text + "\n\n[part of the search failed: " + strings.TrimSpace(complaint) + "]", nil
	case complaint != "":
		return "", fmt.Errorf("rg: %s", strings.TrimSpace(complaint))
	}
	return "", err
}
