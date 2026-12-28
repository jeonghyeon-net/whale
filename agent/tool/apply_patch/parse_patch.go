package apply_patch

import (
	"errors"
	"fmt"
	"strings"
)

const (
	firstLine = "*** Begin Patch"
	lastLine  = "*** End Patch"
)

func parsePatch(patch string) ([]*operation, error) {
	lines := strings.Split(strings.ReplaceAll(strings.TrimSpace(patch), "\r\n", "\n"), "\n")
	end := len(lines) - 1
	if end < 1 || strings.TrimSpace(lines[0]) != firstLine || lines[end] != lastLine {
		return nil, fmt.Errorf("the patch must start with %q and end with %q", firstLine, lastLine)
	}
	var operations []*operation
	var problems []error
	for index, line := range lines[1:end] {
		var err error
		operations, err = readLine(operations, line, index+2)
		problems = append(problems, err)
	}
	for _, operation := range operations {
		problems = append(problems, operation.check())
	}
	return operations, errors.Join(problems...)
}

func readLine(operations []*operation, line string, number int) ([]*operation, error) {
	if next := newOperation(line); next != nil {
		return append(operations, next), nil
	}
	if len(operations) == 0 {
		return nil, fmt.Errorf("line %d: expected an Add File, Update File or Delete File header", number)
	}
	if err := operations[len(operations)-1].read(line); err != nil {
		return operations, fmt.Errorf("line %d: %w", number, err)
	}
	return operations, nil
}
