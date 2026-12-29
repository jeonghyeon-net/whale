package apply_patch

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type action string

const (
	add    action = "Add"
	update action = "Update"
	remove action = "Delete"
)

type operation struct {
	action  action
	path    string
	moveTo  string
	content strings.Builder
	hunks   []*hunk
}

func newOperation(line string) *operation {
	header, path, _ := strings.Cut(line, " File: ")
	name, _ := strings.CutPrefix(header, "*** ")
	if name == header || !slices.Contains([]action{add, update, remove}, action(name)) {
		return nil
	}
	return &operation{action: action(name), path: strings.TrimSpace(path)}
}

func (o *operation) read(line string) error {
	switch {
	case o.action == update:
		return o.readUpdate(line)
	case o.action == add && strings.HasPrefix(line, "+"):
		fmt.Fprintln(&o.content, line[1:])
		return nil
	case o.action == remove && strings.TrimSpace(line) == "":
		return nil
	}
	return errors.New("expected an Add File, Update File or Delete File header; every line of an added file starts with +")
}

func (o *operation) readUpdate(line string) error {
	if target, found := strings.CutPrefix(line, "*** Move to: "); found && len(o.hunks) == 0 {
		o.moveTo = strings.TrimSpace(target)
		return nil
	}
	if anchor, found := strings.CutPrefix(line, "@@"); found {
		o.hunks = append(o.hunks, &hunk{anchor: strings.TrimPrefix(anchor, " ")})
		return nil
	}
	if len(o.hunks) == 0 && strings.TrimSpace(line) == "" {
		return nil
	}
	if len(o.hunks) == 0 {
		o.hunks = append(o.hunks, &hunk{})
	}
	return o.hunks[len(o.hunks)-1].read(line)
}

func (o *operation) check() error {
	if o.path == "" {
		return errors.New("a file header has no path")
	}
	if o.action == update && len(o.hunks) == 0 && o.moveTo == "" {
		return fmt.Errorf("the update of %s changes nothing", o.path)
	}
	return nil
}
