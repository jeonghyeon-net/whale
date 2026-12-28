package skill

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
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
