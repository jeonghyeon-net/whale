package openai

import (
	"context"
	"encoding/json/v2"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

const helperPath = "WHALE_OPENAI_TEST_SETTINGS"

func TestRenewsBeforeExpiryAndSaves(t *testing.T) {
	fake := startFake(t)
	path := fake.save(t, planAccount("plus", 4*time.Minute))
	mustNot(t, os.WriteFile(path+".new", []byte("left by a crash"), 0o644))
	_, err := mustOpen(t, path).Model(t.Context(), {ID: "gpt-6"})
	mustNot(t, err)
	fake.wantTokens(t, "access-1")
	saved, err := settingsFile{path: path}.read()
	mustNot(t, err)
	if plan := saved.Accounts[0].ChatGPT; plan.RefreshToken != "refresh-1" || time.Until(plan.ExpiresAt) < 50*time.Minute {
		t.Fatalf("%+v", plan)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal(info, err)
	}
	if _, err := os.Stat(path + ".new"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the temporary file is still there")
	}
}

func TestRejectedTokenIsRenewedOnce(t *testing.T) {
	fake := startFake(t)
	model := fake.openModel(t, planAccount("plus", time.Hour), keyAccount("b"))
	fake.answers["access-0"] = []string{`401 {"detail":"expired"}`}
	mustReply(t, model, ask(userSays("hi")))
	fake.wantTokens(t, "access-0", "access-1")

	fake.answers["access-1"] = []string{`401 {"detail":"expired"}`}
	fake.answers["access-2"] = []string{`401 {"detail":"expired"}`}
	mustReply(t, model, ask(userSays("hi")))
	fake.wantTokens(t, "access-1", "access-2", "sk-b")
}

func TestProvidersAndGoroutinesShareOneRenewal(t *testing.T) {
	fake := startFake(t)
	path := fake.save(t, planAccount("plus", time.Minute))
	var requests sync.WaitGroup
	for range 10 {
		provider := mustOpen(t, path)
		requests.Go(func() { listOrReport(t, provider) })
		requests.Go(func() { listOrReport(t, provider) })
	}
	requests.Wait()
	fake.wantRefreshes(t, 1)
}

func listOrReport(t *testing.T, provider *Provider) {
	if _, err := provider.Models(t.Context()); err != nil {
		t.Error(err)
	}
}

func TestProcessesShareOneRenewal(t *testing.T) {
	fake := startFake(t)
	path := fake.save(t, planAccount("plus", time.Minute))
	var processes sync.WaitGroup
	for range 8 {
		processes.Go(func() { runHelper(t, path) })
	}
	processes.Wait()
	fake.wantRefreshes(t, 1)
	fake.wantTokens(t, "access-1", "access-1", "access-1", "access-1", "access-1", "access-1", "access-1", "access-1")
}

func runHelper(t *testing.T, path string) {
	command := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestHelperProcess$")
	command.Env = append(os.Environ(), helperPath+"="+path)
	if output, err := command.CombinedOutput(); err != nil {
		t.Errorf("%v: %s", err, output)
	}
}

func TestHelperProcess(t *testing.T) {
	path := os.Getenv(helperPath)
	if path == "" {
		t.Skip("runs only inside TestProcessesShareOneRenewal")
	}
	listOrReport(t, mustOpen(t, path))
}

func TestHandEditsDuringARenewalSurvive(t *testing.T) {
	fake := startFake(t)
	path := fake.save(t, planAccount("plus", time.Minute))
	provider := mustOpen(t, path)
	fake.onRefresh = func() {
		edited := strings.Replace(readFile(t, path), `"accounts": [`, `"accounts": [{"name":"new","api_key":"sk-new"},`, 1)
		mustNot(t, os.WriteFile(path, []byte(edited), 0o600))
	}
	listOrReport(t, provider)
	saved := readFile(t, path)
	if !strings.Contains(saved, "sk-new") || !strings.Contains(saved, "refresh-1") {
		t.Fatal(saved)
	}
}

func TestNewTokenSurvivesAFailedSave(t *testing.T) {
	fake := startFake(t)
	path := fake.save(t, planAccount("plus", -time.Minute))
	provider := mustOpen(t, path)
	original := readFile(t, path)
	fake.onRefresh = func() { mustNot(t, os.WriteFile(path, []byte(`{"accounts":[{`), 0o600)) }
	_, err := provider.Models(t.Context())
	canonical, resolveErr := filepath.EvalSymlinks(path)
	mustNot(t, resolveErr)
	wantError(t, err, "fix "+canonical)

	mustNot(t, os.WriteFile(path, []byte(original), 0o600))
	listOrReport(t, provider)
	fake.wantRefreshes(t, 1)
	fake.wantTokens(t, "access-1")
	if saved := readFile(t, path); !strings.Contains(saved, "refresh-1") {
		t.Fatal(saved)
	}
}

func TestCancelDoesNotStopARenewal(t *testing.T) {
	fake := startFake(t)
	provider := fake.open(t, planAccount("plus", time.Minute))
	ctx, cancel := context.WithCancel(t.Context())
	release := make(chan struct{})
	fake.onRefresh = func() {
		cancel()
		<-release
	}
	_, err := provider.Models(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	close(release)
	listOrReport(t, provider)
	fake.wantRefreshes(t, 1)
	fake.wantTokens(t, "access-1")
}

func TestRenewalGivesUpWaitingForTheSettingsLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "openai.json")
	file := settingsFile{path: path}
	lock, err := file.lock(t.Context())
	mustNot(t, err)
	defer lock.release()
	old := fileLockWait
	fileLockWait = 50 * time.Millisecond
	t.Cleanup(func() { fileLockWait = old })
	start := time.Now()
	one := account{name: "plus", file: file}
	_, failure := one.renew("token")
	if failure == nil || failure.Kind != responses.ErrorKindConnection || !failure.Retryable() || !strings.Contains(failure.Message, "locked") {
		t.Fatalf("%+v", failure)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("renew waited %s", elapsed)
	}
}

func TestRenewalSettingsReadFailureIsRetryable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "openai.json")
	mustNot(t, os.WriteFile(path, []byte(`{"accounts":[{`), 0o600))
	one := account{name: "plus", file: settingsFile{path: path}}
	_, failure := one.renew("token")
	if failure == nil || failure.Kind != responses.ErrorKindConnection || !failure.Retryable() || !strings.Contains(failure.Message, "fix "+path) {
		t.Fatalf("%+v", failure)
	}
}

func TestDeadRefreshTokenAsksToSignInAndRotates(t *testing.T) {
	fake := startFake(t)
	model := fake.openModel(t, planAccount("plus", time.Hour), keyAccount("b"))
	plus := model.provider.accounts[0]
	dead := planAccount("plus", -time.Minute)
	dead.ChatGPT.RefreshToken = "used"
	mustNot(t, plus.file.put(dead))
	plus.replaceSettings(dead)
	mustReply(t, model, ask(userSays("hi")))
	fake.wantTokens(t, "sk-b")
	fake.answers["sk-b"] = []string{limitFailure}
	_, err := model.Reply(t.Context(), ask(userSays("hi")))
	wantError(t, err, "plus: authentication: sign in to ChatGPT again")
	wantError(t, err, "refresh_token_reused")
}

func TestStillValidTokenIsUsedWhenRenewalFails(t *testing.T) {
	fake := startFake(t)
	path := fake.save(t, planAccount("plus", time.Minute))
	provider := mustOpen(t, path)
	provider.accounts[0].auth.url = "http://127.0.0.1:1"
	listOrReport(t, provider)
	fake.wantTokens(t, "access-0")
	if names, _ := filepath.Glob(path + "*"); len(names) != 2 {
		t.Fatal(names)
	}
}

func TestRefreshTimeFollowsTheServer(t *testing.T) {
	now := time.Unix(1_790_000_000, 0).UTC()
	want := map[string]time.Duration{
		`{"expires_in":3600}`:                                              54 * time.Minute,
		`{"expires_in":100}`:                                               90 * time.Second,
		`{"expires_in":3600,"earliest_refresh_at":null}`:                   54 * time.Minute,
		`{"expires_in":3600,"earliest_refresh_at":1790000060}`:             54 * time.Minute,
		`{"expires_in":3600,"earliest_refresh_at":1790003480}`:             58 * time.Minute,
		`{"expires_in":3600,"earliest_refresh_at":"2026-09-21T15:11:20Z"}`: 58 * time.Minute,
	}
	for text, after := range want {
		var tokens tokenAnswer
		mustNot(t, json.Unmarshal([]byte(text), &tokens))
		wantLines(t, []string{text, tokens.refreshTime(now).Sub(now).String()}, text, after.String())
	}
}

func TestSilentServerIsGivenUp(t *testing.T) {
	fake := startFake(t)
	silent := make(chan struct{})
	t.Cleanup(func() { close(silent) })
	provider := fake.open(t, planAccount("plus", -time.Minute))
	provider.accounts[0].auth.maxSilence = 20 * time.Millisecond
	fake.onRefresh = func() { <-silent }
	_, err := provider.Models(t.Context())
	wantError(t, err, "connection: no data received for 20ms")
}
