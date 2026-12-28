package openai

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

const fakeCodex = `#!/bin/sh
while read -r line; do case "$line" in
*account/read*) echo '{"method":"noise"}'; echo '{"id":2,"result":{"account":{"email":"Me@example.com"}}}' ;;
*rateLimits/read*) echo '{"id":3,"result":{"rateLimits":{"primary":{"usedPercent":12,"windowDurationMins":300,"resetsAt":100},"secondary":{"usedPercent":40,"windowDurationMins":10080,"resetsAt":200}}}}' ;;
esac; done
`

func usageOf(t *testing.T, codex, email string) loop.AccountUsage {
	t.Helper()
	folder := t.TempDir()
	mustNot(t, os.WriteFile(filepath.Join(folder, "codex"), []byte(codex), 0o700))
	t.Setenv("PATH", folder)
	account := planAccount("plus", time.Hour)
	account.ChatGPT.Email = email
	return startFake(t).open(t, account).Usage(t.Context())[0]
}

func TestPlanUsageComesFromCodex(t *testing.T) {
	usage := usageOf(t, fakeCodex, "me@example.com")
	want := []loop.UsageWindow{
		{Name: "5-hour", UsedPercent: 12, ResetsAt: time.Unix(100, 0)},
		{Name: "7-day", UsedPercent: 40, ResetsAt: time.Unix(200, 0)},
	}
	if usage.Problem != nil || !reflect.DeepEqual(usage.Windows, want) {
		t.Fatalf("%+v", usage)
	}
}

func TestUsageOfAnotherCodexAccountIsNotShown(t *testing.T) {
	wantError(t, usageOf(t, fakeCodex, "other@example.com").Problem, "with the same account")
	wantError(t, usageOf(t, "#!/bin/sh\necho '{\"id\":3,\"error\":{\"message\":\"not signed in\"}}'\n", "me@example.com").Problem, "with the same account")
}
