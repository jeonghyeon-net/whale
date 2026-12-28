package agent

import (
	"strings"
	"testing"
)

func TestSystemPromptCarriesWhaleChanBrand(t *testing.T) {
	for _, want := range []string{"Whale-chan", "딥식쟝", "ホエールチャン", "鲸鱼娘", "鯨魚娘", "white rice", "해요체"} {
		if !strings.Contains(basePrompt, want) {
			t.Errorf("system prompt missing %q", want)
		}
	}
}
