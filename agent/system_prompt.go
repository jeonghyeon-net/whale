package agent

import (
	_ "embed"
	"slices"
	"strconv"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/instructions"
	"github.com/jeonghyeon-net/whale/agent/memory"
	"github.com/jeonghyeon-net/whale/agent/tool/grep"
)

//go:embed system_prompt.md
var basePrompt string

func (t *team) systemPrompt(model *model) string {
	options, maxBytes := t.options, model.maxOutputBytes
	values := strings.NewReplacer("{model}", string(model.route.Model), "{directory}", strconv.Quote(options.Directory))
	parts := []string{
		strings.TrimSpace(values.Replace(basePrompt)),
		searchGuidance(),
		sessionTitleGuidance,
		sessionHistoryGuidance,
		model.skills.Catalog(maxBytes),
		t.servers.Instructions(maxBytes),
		memory.Prompt(options.Home, options.Directory, maxBytes),
		instructions.Load(options.Home, options.Directory, maxBytes),
	}
	isEmpty := func(part string) bool { return part == "" }
	return strings.Join(slices.DeleteFunc(parts, isEmpty), "\n\n")
}

const sessionHistoryGuidance = "Use the sessions tool — not bash or raw file reads — to list earlier sessions, read a prior conversation, or search what was discussed before."

const sessionTitleGuidance = "Maintain the session title with set_session_title. Call it early in the first turn once the user's task is clear, and again only when the topic changes. Use 3–8 concise words in the user's language that name the concrete subject, not a generic label. Never mention the title or the tool call to the user."

func searchGuidance() string {
	if !grep.IsAvailable() {
		return ""
	}
	return "Use the glob tool — not shell find or ls — to find files by name, and the grep tool — not shell grep or rg — to search file contents. Use read on a matched file when you need surrounding context."
}
