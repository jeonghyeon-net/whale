package mcp

import (
	"bytes"
	"encoding/base64"
	"encoding/json/v2"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestToolNames(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("a", 80)
	names := map[string]bool{
		publicToolName("a", "b__c"):    true,
		publicToolName("a__b", "c"):    true,
		publicToolName("a_", "b"):      true,
		publicToolName("a", "_b"):      true,
		publicToolName("a", "b c"):     true,
		publicToolName("a", "b.c"):     true,
		publicToolName("a", long):      true,
		publicToolName("a", long+"b"):  true,
		publicToolName("서버", "search"): true,
	}
	for name := range names {
		wantValidName(t, name)
	}
	if len(names) != 9 {
		t.Fatalf("names collide: %v", names)
	}
	wantText(t, publicToolName("github", "create_issue"), "mcp__github__create_issue")
}

func wantValidName(t *testing.T, name string) {
	t.Helper()
	if len(name) > 64 || invalidNameCharacter.MatchString(name) {
		t.Fatalf("invalid name %q", name)
	}
}

func TestResultsBecomeText(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		`{"content":[{"type":"text","text":"a"},{"type":"image","data":"eHg=","mimeType":"image/png"},{"type":"text","text":"b"}],"structuredContent":{"x":1}}`: "a\n[image unavailable: this is not a readable PNG, JPEG, WebP or GIF image: image: unknown format]\nb",
		`{"content":[{"type":"audio","data":"xx"}],"structuredContent":{"x":1}}`:                                                                                "[audio result unsupported: unknown media type]\n{\"x\":1}",
		`{"content":[{"type":"resource_link","name":"n","uri":"file:///n"},{"type":"new"}]}`:                                                                    "Resource link: n (file:///n)\n[unsupported MCP content type: new]",
		`{"content":[{"type":"resource","resource":{"uri":"u","text":"inside"}},{"type":"resource","resource":{"uri":"u","blob":"xx"}}]}`:                       "inside\n[embedded resource unsupported: u (unknown media type)]",
		`{"content":[],"resultType":"complete"}`:                         "(tool returned no model-visible content)",
		`{"content":[{"type":"text","text":"bad date"}],"isError":true}`: "bad date",
		`{"resultType":"input_required"}`:                                `unsupported result type "input_required": the tool asks for something whale cannot answer`,
	}
	for data, want := range cases {
		wantText(t, readResult(t, data), want)
	}
}

func readResult(t *testing.T, data string) string {
	t.Helper()
	var result callResult
	if err := json.Unmarshal([]byte(data), &result); err != nil {
		t.Fatal(err)
	}
	result.prepareImages()
	text, err := result.text("tool"), result.problem("tool")
	if (err != nil) != (result.IsError || result.Type == "input_required") {
		t.Fatalf("got error %v for %s", err, data)
	}
	if err != nil {
		return err.Error()
	}
	return text
}

func TestLongOutputIsSaved(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", cache)
	got := openFake(t, "").mustRun(t, "text.echo", `{"text":"가나다","count":1000}`)
	shown, notice, _ := strings.Cut(got, "\n")
	wantText(t, shown, strings.Repeat("가나다", 111))
	_, rest, _ := strings.Cut(notice, "[output cut; only the beginning is shown. Full output: ")
	saved, err := os.ReadFile(strings.TrimSuffix(rest, "]"))
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, string(saved), strings.Repeat("가나다", 1000))
}

func TestSavedOutputsShareTheFreeDiskSpace(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", cache)
	first, err := saveOutput("first")
	if err != nil {
		t.Fatal(err)
	}
	var disk syscall.Statfs_t
	syscall.Statfs(cache, &disk)
	os.Truncate(first, int64(disk.Bavail)*int64(disk.Bsize)/50)
	second, _ := saveOutput("second")
	third, _ := saveOutput("third")
	if _, err := os.Stat(first); err == nil {
		t.Fatal("the oldest file is still there")
	}
	for _, path := range []string{second, third} {
		wantFile(t, path)
	}
}

func TestCachedOutputIsReusedBeforeEviction(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", cache)
	first, err := saveOutput("first")
	if err != nil {
		t.Fatal(err)
	}
	var disk syscall.Statfs_t
	syscall.Statfs(cache, &disk)
	huge := int64(disk.Bavail) * int64(disk.Bsize) / 50
	if err := os.Truncate(first, huge); err != nil {
		t.Fatal(err)
	}
	again, err := saveOutput("first")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, again, first)
	info, err := os.Stat(first)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != huge {
		t.Fatalf("the cached file was rewritten to %d bytes", info.Size())
	}
}

func TestEvictionIgnoresUnfinishedOutputs(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", cache)
	seed, err := saveOutput("seed")
	if err != nil {
		t.Fatal(err)
	}
	unfinished := filepath.Join(filepath.Dir(seed), "unfinished-old")
	if err := os.WriteFile(unfinished, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var disk syscall.Statfs_t
	syscall.Statfs(cache, &disk)
	if err := os.Truncate(unfinished, int64(disk.Bavail)*int64(disk.Bsize)/50); err != nil {
		t.Fatal(err)
	}
	old := time.Unix(1, 0)
	if err := os.Chtimes(unfinished, old, old); err != nil {
		t.Fatal(err)
	}
	if _, err := saveOutput("new"); err != nil {
		t.Fatal(err)
	}
	wantFile(t, unfinished)
}

func TestMakeRoomReportsRemoveFailure(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("directory permissions do not stop root")
	}
	directory := t.TempDir()
	old := filepath.Join(directory, "old.txt")
	if err := os.WriteFile(old, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var disk syscall.Statfs_t
	syscall.Statfs(directory, &disk)
	if err := os.Truncate(old, int64(disk.Bavail)*int64(disk.Bsize)/50); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(directory, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(directory, 0o700) })
	if err := makeRoom(directory, 1); err == nil {
		t.Fatal("makeRoom hid a failed removal")
	}
}

func wantFile(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestUnsavedOutputSaysSo(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", "/dev/null")
	t.Setenv("HOME", "/dev/null")
	wantContains(t, limitText("abcdef", 3), "abc\n[output cut; only the beginning is shown. The full output could not be saved: ")
}

func TestBadArgumentsAreRefused(t *testing.T) {
	t.Parallel()
	opened := openFake(t, "")
	for _, arguments := range []string{"", `"text"`, `{"a":`, `null`} {
		opened.mustFail(t, "text.echo", arguments, "invalid arguments")
	}
}

func TestImagesComeWithTheResult(t *testing.T) {
	var encoded bytes.Buffer
	png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 3, 2)))
	result := callResult{Content: {{Type: "image", Data: base64.StdEncoding.EncodeToString(encoded.Bytes())}, {Type: "text", Text: "a"}}}
	result.prepareImages()
	wantText(t, result.text("tool"), "[image: image/png, 3 x 2 pixels]\na")
	for mediaType, content := range result.images() {
		wantText(t, mediaType, "image/png")
		wantText(t, string(content), encoded.String())
	}
}

func TestImageLimitsRejectImages(t *testing.T) {
	t.Parallel()
	var encoded bytes.Buffer
	png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 3, 2)))
	data := base64.StdEncoding.EncodeToString(encoded.Bytes())
	size := len(encoded.Bytes())
	one := callResult{Content: []contentPart{{Type: "image", Data: data}}}
	one.prepareImagesWithLimits(imageLimits{maxImageBytes: size - 1, maxImages: 10, maxTotalBytes: 1 << 20})
	wantContains(t, one.text("tool"), "the image is too large to attach")
	for range one.images() {
		t.Fatal("an oversized image was kept")
	}
	two := callResult{Content: []contentPart{{Type: "image", Data: data}, {Type: "image", Data: data}}}
	two.prepareImagesWithLimits(imageLimits{maxImageBytes: size, maxImages: 1, maxTotalBytes: 1 << 30})
	wantContains(t, two.text("tool"), "too many images (at most 1)")
	count := 0
	for range two.images() {
		count++
	}
	if count != 1 {
		t.Fatalf("kept %d images", count)
	}
	total := callResult{Content: []contentPart{{Type: "image", Data: data}, {Type: "image", Data: data}}}
	total.prepareImagesWithLimits(imageLimits{maxImageBytes: size, maxImages: 10, maxTotalBytes: int64(size)})
	wantContains(t, total.text("tool"), "images are too large to attach: over")
	count = 0
	for range total.images() {
		count++
	}
	if count != 1 {
		t.Fatalf("kept %d images", count)
	}
}

func TestSchemasAlwaysHaveProperties(t *testing.T) {
	wantText(t, string(withProperties([]byte(`{"type":"object"}`))), `{"properties":{},"type":"object"}`)
	wantText(t, string(withProperties([]byte(`null`))), `{"type":"object","properties":{}}`)
	wantText(t, string(withProperties([]byte(`{"type":"object","properties":{"a":{}}}`))), `{"type":"object","properties":{"a":{}}}`)
}
