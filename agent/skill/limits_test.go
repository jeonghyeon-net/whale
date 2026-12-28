package skill

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func saveManySkills(t testing.TB, count int, description string) string {
	t.Helper()
	home := t.TempDir()
	for i := range count {
		saveSkill(t, filepath.Join(home, ".whale/skills"), fmt.Sprintf("skill-%03d", i), description)
	}
	return home
}

func TestDescriptionsAreCutOnlyWhenTheyDoNotFit(t *testing.T) {
	long := strings.Repeat("가", 3000)
	home := saveManySkills(t, 1, long)
	saveSkill(t, filepath.Join(home, ".whale/skills"), "small", "whole text")
	skills := New(home, "/missing", enoughBytes)
	wantContains(t, skills.Catalog(enoughBytes), "- `skill-000`: "+long+"\n- `small`: whole text\n")
	wantContains(t, skills.Catalog(343), "- `skill-000`: "+strings.Repeat("가", 101)+"...\n- `small`: whole text\n")
}

func TestCatalogNamesEverySkillWhileItCan(t *testing.T) {
	skills := New(saveManySkills(t, 300, strings.Repeat("words ", 200)), "/missing", enoughBytes)
	got := skills.Catalog(30000)
	if count := strings.Count(got, "\n- `skill-"); count != 300 || len(got) > 31000 || len(got) < 29000 {
		t.Fatalf("listed %d skills in %d bytes", count, len(got))
	}
}

func TestListsTellWhatTheyLeaveOut(t *testing.T) {
	home := saveManySkills(t, 100, "x")
	save(t, filepath.Join(home, ".whale/skills/broken", fileName), "")
	skills := New(home, "/missing", 105)
	got := skills.Catalog(170)
	wantContains(t, got, "- `skill-009`: x\n(90 more skills are not listed here. Look for them in /missing/.whale/skills, ")
	wantContains(t, skills.Catalog(1), "cannot be loaded:\n(1 more)\n")
	wantError(t, skills.LoadForModel, "missing", "skill-009\n(90 more in /missing/.whale/skills, ")
}

func TestSkillIsCutOnlyWhenItDoesNotFit(t *testing.T) {
	home := t.TempDir()
	body := strings.TrimSpace(strings.Repeat("가 line\n", 1<<20))
	save(t, filepath.Join(home, ".whale/skills/huge", fileName), "---\ndescription: x\n---\n"+body)
	got := mustLoad(t, New(home, "/missing", 9000).LoadForModel, "huge")
	wantContains(t, got, "huge/SKILL.md from line 1001 for the rest.)")
	if len(got) > 10000 || !utf8.ValidString(got) {
		t.Fatalf("returned %d bytes", len(got))
	}
	whole := mustLoad(t, New(home, "/missing", 100<<20).LoadForModel, "huge")
	wantContains(t, whole, "\n"+body+"\n</skill_instructions>")
}

func BenchmarkCatalog(b *testing.B) {
	skills := New(saveManySkills(b, 500, strings.Repeat("words ", 50)), "/missing", enoughBytes)
	for b.Loop() {
		skills.Catalog(30000)
	}
}
