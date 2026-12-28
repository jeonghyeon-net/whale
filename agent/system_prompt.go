package agent

import (
	_ "embed"
	"slices"
	"strconv"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/instructions"
	"github.com/jeonghyeon-net/whale/agent/mcp"
	"github.com/jeonghyeon-net/whale/agent/memory"
	"github.com/jeonghyeon-net/whale/agent/skill"
)

//go:embed system_prompt.md
var basePrompt string

func systemPrompt(options Options, skills skill.Skills, servers *mcp.Servers) string {
	maxBytes := options.MaxOutputBytes
	values := strings.NewReplacer("{model}", string(options.ModelID), "{directory}", strconv.Quote(options.Directory))
	parts := []string{
		strings.TrimSpace(values.Replace(basePrompt)),
		skills.Catalog(maxBytes),
		servers.Instructions(maxBytes),
		memory.Prompt(options.Home, options.Directory, maxBytes),
		instructions.Load(options.Home, options.Directory, maxBytes),
	}
	isEmpty := func(part string) bool { return part == "" }
	return strings.Join(slices.DeleteFunc(parts, isEmpty), "\n\n")
}
