package skill

import (
	"fmt"
	"slices"
	"strings"
)

type Description struct {
	Name string
	Text string
}

func (s Skills) ForUser() []Description {
	usable, _ := s.find()
	var descriptions []Description
	for _, skill := range usable {
		descriptions = append(descriptions, {Name: skill.name, Text: skill.description})
	}
	return descriptions
}

func (s Skills) LoadForUser(name string) (string, error) {
	skill, err := s.named(name)
	if err != nil {
		return "", err
	}
	return skill.load(s.maxOutputBytes)
}

func (s Skills) LoadForModel(name string) (string, error) {
	skill, err := s.named(name)
	if err != nil {
		return "", err
	}
	if skill.isHidden {
		return "", fmt.Errorf("skill %q is not available for model invocation", name)
	}
	return skill.load(s.maxOutputBytes)
}

func (s Skills) named(name string) (summary, error) {
	usable, broken := s.find()
	hasName := func(skill summary) bool { return skill.name == name }
	if index := slices.IndexFunc(usable, hasName); index >= 0 {
		return usable[index], nil
	}
	if index := slices.IndexFunc(broken, hasName); index >= 0 {
		return {}, fmt.Errorf("skill %q in %s is broken: %w", name, broken[index].folder, broken[index].problem)
	}
	return {}, fmt.Errorf("skill %q is unknown or no longer available. %s", name, s.available(usable))
}

func (s Skills) available(skills []summary) string {
	var names []string
	for _, skill := range listed(skills) {
		names = append(names, skill.name)
	}
	names, dropped := fit(names, s.maxOutputBytes)
	text := "Available skills:\n" + strings.Join(names, "\n")
	if dropped > 0 {
		text += fmt.Sprintf("\n(%d more in %s)", dropped, strings.Join(s.folders, ", "))
	}
	return text
}

func (s Skills) Describe() string {
	usable, broken := s.find()
	var lines []string
	for _, skill := range usable {
		lines = append(lines, "/"+skill.name+"  "+skill.folder)
	}
	for _, skill := range broken {
		lines = append(lines, fmt.Sprintf("%s: %v", skill.folder, skill.problem))
	}
	if len(lines) == 0 {
		return fmt.Sprintf("no skills yet; add one as %s/<name>/SKILL.md", s.forAll)
	}
	return strings.Join(lines, "\n")
}
