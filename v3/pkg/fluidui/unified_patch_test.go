package fluidui

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestParseUnifiedPatch(t *testing.T) {
	text := "diff --git a/notes.txt b/notes.txt\n" +
		"index 1111111..2222222 100644\n" +
		"--- a/notes.txt\n" +
		"+++ b/notes.txt\n" +
		"@@ -1,3 +1,4 @@ notes section\n" +
		" alpha\n" +
		"-old\n" +
		"+new\n" +
		"+extra\n" +
		" omega\n"
	patch, err := ParseUnifiedPatch(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(patch.Files) != 1 {
		t.Fatalf("files: %d", len(patch.Files))
	}
	file := patch.Files[0]
	if file.OldPath != "a/notes.txt" || file.NewPath != "b/notes.txt" {
		t.Fatalf("paths: %q -> %q", file.OldPath, file.NewPath)
	}
	if len(file.Hunks) != 1 {
		t.Fatalf("hunks: %d", len(file.Hunks))
	}
	hunk := file.Hunks[0]
	if hunk.OldStart != 1 || hunk.OldCount != 3 || hunk.NewStart != 1 || hunk.NewCount != 4 {
		t.Fatalf("hunk range: %+v", hunk)
	}
	if hunk.Section != "notes section" {
		t.Fatalf("section: %q", hunk.Section)
	}
	if len(hunk.Lines) != 5 {
		t.Fatalf("lines: %d", len(hunk.Lines))
	}
	if hunk.Lines[0].Kind != DiffEqual || hunk.Lines[1].Kind != DiffDelete || hunk.Lines[2].Kind != DiffInsert ||
		hunk.Lines[3].Kind != DiffInsert || hunk.Lines[4].Kind != DiffEqual {
		t.Fatalf("kinds: %+v", hunk.Lines)
	}
	if hunk.Lines[1].Text != "old\n" || hunk.Lines[2].Text != "new\n" {
		t.Fatalf("content: %+v", hunk.Lines)
	}
	result, conflicts := patch.Apply(map[string]string{"notes.txt": "alpha\nold\nomega\n"})
	if len(conflicts) != 0 {
		t.Fatalf("conflicts: %v", conflicts)
	}
	if got := result["notes.txt"]; got != "alpha\nnew\nextra\nomega\n" {
		t.Fatalf("applied: %q", got)
	}
}

func TestParseUnifiedPatchMultipleFilesAndNoNewline(t *testing.T) {
	text := "--- one.txt\n" +
		"+++ one.txt\n" +
		"@@ -1 +1 @@\n" +
		"-old\n" +
		"\\ No newline at end of file\n" +
		"+new\n" +
		"\\ No newline at end of file\n" +
		"--- two.txt\n" +
		"+++ two.txt\n" +
		"@@ -1,2 +1,2 @@\n" +
		" keep\n" +
		"-before\n" +
		"+after\n"
	patch, err := ParseUnifiedPatch(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(patch.Files) != 2 || len(patch.Files[0].Hunks) != 1 || len(patch.Files[1].Hunks) != 1 {
		t.Fatalf("patch shape: %+v", patch)
	}
	if got := patch.Files[0].Hunks[0].Lines[0].Text; got != "old" {
		t.Fatalf("no-newline deletion: %q", got)
	}
	if got := patch.Files[0].Hunks[0].Lines[1].Text; got != "new" {
		t.Fatalf("no-newline addition: %q", got)
	}
	result, conflicts := patch.Apply(map[string]string{"one.txt": "old", "two.txt": "keep\nbefore\n"})
	if len(conflicts) != 0 {
		t.Fatalf("conflicts: %v", conflicts)
	}
	if result["one.txt"] != "new" || result["two.txt"] != "keep\nafter\n" {
		t.Fatalf("applied: %#v", result)
	}
}

func TestApplyUnifiedPatchCreatesAndDeletesFiles(t *testing.T) {
	add, err := ParseUnifiedPatch("--- /dev/null\n+++ b/created.txt\n@@ -0,0 +1,2 @@\n+one\n+two\n")
	if err != nil {
		t.Fatal(err)
	}
	result, conflicts := add.Apply(map[string]string{})
	if len(conflicts) != 0 || result["created.txt"] != "one\ntwo\n" {
		t.Fatalf("create: %#v / %v", result, conflicts)
	}
	remove, err := ParseUnifiedPatch("--- a/removed.txt\n+++ /dev/null\n@@ -1,2 +0,0 @@\n-one\n-two\n")
	if err != nil {
		t.Fatal(err)
	}
	result, conflicts = remove.Apply(map[string]string{"removed.txt": "one\ntwo\n", "keep.txt": "keep\n"})
	if len(conflicts) != 0 {
		t.Fatalf("delete conflicts: %v", conflicts)
	}
	if _, ok := result["removed.txt"]; ok || result["keep.txt"] != "keep\n" {
		t.Fatalf("delete result: %#v", result)
	}
}

func TestApplyUnifiedPatchConflictLeavesInputUntouched(t *testing.T) {
	patch, err := ParseUnifiedPatch("--- story.txt\n+++ story.txt\n@@ -1,3 +1,3 @@\n alpha\n-old\n+new\n omega\n")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"story.txt": "alpha\nOLD\nomega\n"}
	result, conflicts := patch.Apply(files)
	if result != nil {
		t.Fatalf("conflicting apply returned files: %#v", result)
	}
	if len(conflicts) != 1 {
		t.Fatalf("conflicts: %+v", conflicts)
	}
	conflict := conflicts[0]
	if conflict.File != "story.txt" || conflict.Hunk != 1 || conflict.Line != 5 || conflict.Kind != PatchConflictContext {
		t.Fatalf("conflict: %+v", conflict)
	}
	if conflict.Expected != "old\n" || conflict.Actual != "OLD\n" {
		t.Fatalf("conflict detail: %+v", conflict)
	}
	if files["story.txt"] != "alpha\nOLD\nomega\n" {
		t.Fatalf("input mutated: %q", files["story.txt"])
	}
}

func TestApplyUnifiedPatchMultipleHunksUsesOffsets(t *testing.T) {
	before := "a\nb\nc\nd\ne\nf\ng\nh\ni\nj\nk\nl\nm\nn\n"
	after := "a\nB\nc\nd\ne\nf\ng\nh\ni\nj\nk\nl\nm\nN\n"
	patch := roundTripPatch(t, "offset.txt", before, after)
	if len(patch.Files[0].Hunks) != 2 {
		t.Fatalf("expected two hunks, got %d", len(patch.Files[0].Hunks))
	}
	result, conflicts := patch.Apply(map[string]string{"offset.txt": before})
	if len(conflicts) != 0 || result["offset.txt"] != after {
		t.Fatalf("offset apply: %q / %v", result["offset.txt"], conflicts)
	}
}

func TestUnifiedPatchRoundTripLineEndings(t *testing.T) {
	cases := []struct{ name, before, after string }{
		{"lf", "a\nb\nc\nd\ne\nf\ng\nh\ni\n", "a\nB\nc\nd\ne\nf\ng\nH\ni\n"},
		{"crlf", "a\r\nb\r\nc\r\n", "a\r\nx\r\nc\r\n"},
		{"mixed", "a\r\nb\nc\r\n", "a\r\nB\nc\r\n"},
		{"no final newline", "a\nb", "a\nb\nc"},
		{"removed final newline", "a\nb\n", "a\nb"},
		{"empty to text", "", "one\ntwo\n"},
		{"text to empty", "one\ntwo\n", ""},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			patch := roundTripPatch(t, "sample.txt", test.before, test.after)
			serialized := patch.String()
			if test.name == "crlf" && !strings.Contains(serialized, "x\r\n") {
				t.Fatalf("CRLF content was normalised:\n%q", serialized)
			}
			parsed, err := ParseUnifiedPatch(serialized)
			if err != nil {
				t.Fatal(err)
			}
			result, conflicts := parsed.Apply(map[string]string{"sample.txt": test.before})
			if len(conflicts) != 0 {
				t.Fatalf("conflicts: %v\n%s", conflicts, serialized)
			}
			if result["sample.txt"] != test.after {
				t.Fatalf("round trip: %q != %q\n%s", result["sample.txt"], test.after, serialized)
			}
		})
	}
}

func roundTripPatch(t *testing.T, path, before, after string) UnifiedPatch {
	t.Helper()
	diff, err := CompareText(context.Background(), before, after)
	if err != nil {
		t.Fatal(err)
	}
	text, err := FormatUnifiedPatch(path, diff)
	if err != nil {
		t.Fatal(err)
	}
	patch, err := ParseUnifiedPatch(text)
	if err != nil {
		t.Fatalf("parse formatted patch: %v\n%s", err, text)
	}
	return patch
}

func TestParseUnifiedPatchMalformedLocations(t *testing.T) {
	cases := []struct {
		name string
		text string
		line int
	}{
		{"empty", "", 1},
		{"missing header", "not a patch\n", 1},
		{"missing plus", "--- one.txt\nnot a header\n", 2},
		{"bad hunk prefix", "--- one.txt\n+++ one.txt\n@@ -1 +1 @@\n?bad\n", 4},
		{"short hunk", "--- one.txt\n+++ one.txt\n@@ -1,2 +1,2 @@\n-only\n", 3},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			_, err := ParseUnifiedPatch(test.text)
			var patchErr *PatchError
			if !errors.As(err, &patchErr) {
				t.Fatalf("expected PatchError, got %v", err)
			}
			if patchErr.Line != test.line {
				t.Fatalf("error line %d, want %d: %v", patchErr.Line, test.line, err)
			}
		})
	}
}
