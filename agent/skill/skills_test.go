package skill

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestCatalogText(t *testing.T) {
	home := t.TempDir()
	saveSkill(t, filepath.Join(home, ".agents/skills"), "zebra", "last")
	saveSkill(t, filepath.Join(home, ".whale/skills"), "apple", "a <b> & c")
	want := `<system-reminder>
A skill is a reusable set of task-specific instructions. The following skills are available in this session:

<available_skills>
- $apple$: a &lt;b&gt; &amp; c
- $zebra$: last
</available_skills>

If the user names a skill, or the task clearly matches a skill's description, call the $skill$ tool with the exact skill name before taking task actions. Load all applicable skills, then follow their full instructions. This catalog contains summaries only; do not infer or follow a skill's instructions until it has been loaded.
A user may also invoke a skill directly; its <skill_content> block then appears in this conversation. Follow it, and do not call the $skill$ tool again for that skill.

` + howToCreateIn(home) + `
</system-reminder>`
	if got := New(home, "/missing", enoughBytes).Catalog(enoughBytes); got != strings.ReplaceAll(want, "$", "`") {
		t.Fatalf("got %s", got)
	}
	want = "<system-reminder>\n" + howToCreateIn("/missing") + "\n</system-reminder>"
	if got := New("/missing", "/missing", enoughBytes).Catalog(enoughBytes); got != want {
		t.Fatalf("got %s", got)
	}
}

func howToCreateIn(home string) string {
	return fmt.Sprintf(howToCreate, home+"/.whale/skills", "/missing/.whale/skills")
}

func TestNearestSkillWins(t *testing.T) {
	home, outer := t.TempDir(), t.TempDir()
	project := filepath.Join(outer, "project")
	folders := []string{
		filepath.Join(home, ".agents/skills"),
		filepath.Join(home, ".whale/skills"),
		filepath.Join(project, ".agents/skills"), filepath.Join(project, ".whale/skills"),
	}
	save(t, filepath.Join(outer, ".git/HEAD"), "")
	save(t, filepath.Join(project, ".git"), "gitdir: elsewhere")
	saveSkill(t, filepath.Join(outer, ".agents/skills"), "outside", "outside")
	skills := New(home, filepath.Join(project, "a/b"), enoughBytes)
	for _, folder := range folders {
		saveSkill(t, folder, "same", folder)
		wantContains(t, mustLoad(t, skills.LoadForModel, "same"), "Do "+folder)
		wantContains(t, skills.Catalog(enoughBytes), "<available_skills>\n- `same`: "+folder+"\n</available_skills>")
	}
}

func TestLoadGivesFreshContentAndBaseDirectory(t *testing.T) {
	home := t.TempDir()
	folder := filepath.Join(home, ".whale/skills")
	saveSkill(t, folder, "deploy", "one")
	skills := New(home, "/missing", enoughBytes)
	mustLoad(t, skills.LoadForModel, "deploy")
	saveSkill(t, folder, "deploy", "two")
	want := `<skill_content name="deploy">
<skill_resources>
Base directory for this skill: ` + folder + `/deploy
Resolve relative paths mentioned by this skill against the base directory before using them. Load referenced resources only as needed.
</skill_resources>

<skill_instructions>
Do two
</skill_instructions>
</skill_content>`
	if got := mustLoad(t, skills.LoadForModel, "deploy"); got != want {
		t.Fatalf("got %s", got)
	}
}

func TestCatalogCacheRefreshesChangedAndRemovedSkills(t *testing.T) {
	home := t.TempDir()
	folder := filepath.Join(home, ".whale/skills")
	skills := New(home, "/missing", enoughBytes)
	saveSkill(t, folder, "deploy", "one")
	wantContains(t, skills.Catalog(enoughBytes), "- `deploy`: one\n")
	saveSkill(t, folder, "deploy", "two")
	wantContains(t, skills.Catalog(enoughBytes), "- `deploy`: two\n")
	saveSkill(t, folder, "extra", "three")
	wantContains(t, skills.Catalog(enoughBytes), "- `deploy`: two\n- `extra`: three\n")
	if err := os.RemoveAll(filepath.Join(folder, "deploy")); err != nil {
		t.Fatal(err)
	}
	got := skills.Catalog(enoughBytes)
	if strings.Contains(got, "`deploy`") || !strings.Contains(got, "- `extra`: three\n") {
		t.Fatalf("stale cache: %s", got)
	}
}

func TestCatalogRetriesFailedSkillWithoutStampChange(t *testing.T) {
	home := t.TempDir()
	folder := filepath.Join(home, ".whale/skills")
	path := filepath.Join(folder, "deploy", fileName)
	valid := "---\nname: deploy\ndescription: one\n---\nbody\n"
	broken := "no header" + strings.Repeat("x", len(valid)-len("no header"))
	if len(broken) != len(valid) {
		t.Fatalf("test setup produced lengths %d and %d", len(broken), len(valid))
	}
	save(t, path, broken)
	when := time.Unix(1_700_000_000, 0)
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	skills := New(home, "/missing", enoughBytes)
	usable, failed := skills.find()
	if len(usable) != 0 || len(failed) != 1 {
		t.Fatalf("got usable %+v and failed %+v", usable, failed)
	}
	save(t, path, valid)
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if stampOf(before) != stampOf(after) {
		t.Fatalf("stamp changed from %+v to %+v", stampOf(before), stampOf(after))
	}
	usable, failed = skills.find()
	if len(usable) != 1 || len(failed) != 0 || usable[0].name != "deploy" || usable[0].description != "one" {
		t.Fatalf("failed summary was cached: usable %+v, failed %+v", usable, failed)
	}
}

func TestCatalogCanBeUsedConcurrently(t *testing.T) {
	home := t.TempDir()
	folder := filepath.Join(home, ".whale/skills")
	for index := range 20 {
		saveSkill(t, folder, fmt.Sprintf("skill-%02d", index), "description")
	}
	skills := New(home, "/missing", enoughBytes)
	var group sync.WaitGroup
	for range 8 {
		group.Add(1)
		go func() {
			defer group.Done()
			for range 5 {
				if got := skills.Catalog(enoughBytes); !strings.Contains(got, "- `skill-00`: description\n") {
					t.Errorf("missing skill: %s", got)
					return
				}
			}
		}()
	}
	group.Wait()
}

func TestSummaryHeaderRespectsByteLimit(t *testing.T) {
	header := "---\nname: x\ndescription: x\n---\n"
	path := filepath.Join(t.TempDir(), fileName)
	save(t, path, header+strings.Repeat("body\n", 100))
	got, err := readSummaryHeader(path, len(header))
	if err != nil || got != "name: x\ndescription: x" {
		t.Fatalf("at limit: got %q, %v", got, err)
	}
	if _, err := readSummaryHeader(path, len(header)-4); err == nil {
		t.Fatal("accepted a header cut before its closing line")
	}
}

func TestHiddenSkillLoadsOnlyForTheUser(t *testing.T) {
	home := t.TempDir()
	saveSkill(t, filepath.Join(home, ".whale/skills"), "hidden", "x\ndisable-model-invocation: true # reason")
	saveSkill(t, filepath.Join(home, ".whale/skills"), "shown", "y\ndisable-model-invocation: false")
	skills := New(home, "/missing", enoughBytes)
	wantContains(t, skills.Catalog(enoughBytes), "<available_skills>\n- `shown`: y\n</available_skills>")
	wantContains(t, mustLoad(t, skills.LoadForUser, "hidden"), "Do x")
	wantError(t, skills.LoadForModel, "hidden", "not available for model invocation")
	wantError(t, skills.LoadForModel, "missing", "Available skills:\nshown")
}

func TestBrokenSkillsAreNamedWithTheReason(t *testing.T) {
	home := t.TempDir()
	folder := filepath.Join(home, ".whale/skills")
	saveSkill(t, folder, "Good_1", "good")
	save(t, filepath.Join(folder, "unnamed", fileName), "---\ndescription: named by its folder\n---\ntext")
	save(t, filepath.Join(folder, "no-header", fileName), "text")
	save(t, filepath.Join(folder, "open-header", fileName), "---\ndescription: x\n"+strings.Repeat("x\n", 5<<20))
	save(t, filepath.Join(folder, "no-description", fileName), "---\nname: no-description\n---\ntext")
	save(t, filepath.Join(folder, "bad-name", fileName), "---\nname: a<b\ndescription: x\n---\ntext")
	save(t, filepath.Join(folder, "binary", fileName), "---\ndescription: \x00\n---\ntext")
	save(t, filepath.Join(folder, "not-a-skill/other"), "")
	save(t, filepath.Join(folder, "loose-file"), "")
	save(t, filepath.Join(folder, "pipe/other"), "")
	if err := syscall.Mkfifo(filepath.Join(folder, "pipe", fileName), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("loop", filepath.Join(folder, "loop")); err != nil {
		t.Fatal(err)
	}
	skills := New(home, "/missing", enoughBytes)
	got := strings.ReplaceAll(skills.Catalog(enoughBytes), folder+"/", "")
	wantContains(t, got, "<available_skills>\n- `Good_1`: good\n- `unnamed`: named by its folder\n</available_skills>")
	wantContains(t, got, `

These skills are broken and cannot be loaded:
- bad-name: the name "a&lt;b" may only have letters, digits, - and _
- binary: not a text file
- loop: open loop/SKILL.md: too many levels of symbolic links
- no-description: the frontmatter has no description
- no-header: the file has no complete frontmatter
- open-header: the file has no complete frontmatter
- pipe: not a regular file
`)
	wantError(t, skills.LoadForUser, "no-header", "is broken: the file has no complete frontmatter")
}
