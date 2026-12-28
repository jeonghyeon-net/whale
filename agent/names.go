package agent

import (
	"fmt"
	"regexp"
	"slices"
)

var usableName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

func (t *team) chooseName(wanted Name) (Name, error) {
	if wanted == "" {
		return t.unusedName(), nil
	}
	if wanted == leadName || !usableName.MatchString(string(wanted)) {
		return "", fmt.Errorf("agent name %q is not allowed: use lower-case letters, digits, and hyphens, starting with a letter, at most 32 characters", wanted)
	}
	if t.find(wanted) != nil {
		return "", fmt.Errorf("agent name %q is already used by another subagent you created; choose another name", wanted)
	}
	return wanted, nil
}

func (t *team) unusedName() Name {
	number := len(t.members) + 1
	name := Name(fmt.Sprintf("agent-%d", number))
	for t.find(name) != nil {
		number++
		name = Name(fmt.Sprintf("agent-%d", number))
	}
	return name
}

func (t *team) find(name Name) *member {
	index := slices.IndexFunc(t.members, func(one *member) bool { return one.name == name })
	if index < 0 {
		return nil
	}
	return t.members[index]
}
