package agent

import (
	"slices"
	"strings"
	"testing"
)

func TestSystemPromptCarriesWhaleChanBrand(t *testing.T) {
	names := []string{"Whale-chan", "🐳 고래", "ホエールチャン", "鲸鱼娘", "鯨魚娘"}
	isMissing := func(name string) bool { return !strings.Contains(basePrompt, name) }
	if slices.ContainsFunc(names, isMissing) {
		t.Fatalf("the system prompt lacks one of %q", names)
	}
}
