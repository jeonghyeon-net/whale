package apply_patch

import "testing"

func TestSeparatingBlankLinesAreNotContext(t *testing.T) {
	directory := folder(t, map[string]string{"f": "a\nb\n\nc\nb\n"})
	if _, err := runPatch(t, directory, "*** Update File: f\n\n@@\n-b\n+X"); err != nil {
		t.Fatal(err)
	}
	wantFile(t, directory, "f", "a\nX\n\nc\nb\n")
}

func TestABlankLineThatChangesThePlaceIsRefused(t *testing.T) {
	directory := folder(t, map[string]string{"f": "a\nb\nc\nb\n\nd\n"})
	_, err := runPatch(t, directory, "*** Update File: f\n@@\n-b\n+X\n\n*** Add File: g\n+new")
	wantError(t, err, "empty last line")
	wantFile(t, directory, "f", "a\nb\nc\nb\n\nd\n")
}

func TestAPatchMustChangeSomething(t *testing.T) {
	directory := folder(t, map[string]string{"f": "a\nb\n", "korean": "\xb9\xae\n"})
	_, err := runPatch(t, directory, "*** Update File: f\n@@\n-b\n+b")
	wantError(t, err, "changes nothing")
	_, err = runPatch(t, directory, "*** Update File: korean\n@@\n+문서")
	wantError(t, err, "not UTF-8")
}

func TestLinesForTheEndGoToTheEnd(t *testing.T) {
	directory := folder(t, map[string]string{"f": "a\nb\nc\n"})
	if _, err := runPatch(t, directory, "*** Update File: f\n@@ a\n+last\n*** End of File"); err != nil {
		t.Fatal(err)
	}
	wantFile(t, directory, "f", "a\nb\nc\nlast\n")
}
