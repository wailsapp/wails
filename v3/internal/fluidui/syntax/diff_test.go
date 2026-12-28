package syntax

import (
	"reflect"
	"strings"
	"testing"
)

const gitDiff = `diff --git a/config.go b/config.go
index 3b18e51..a9c2f04 100644
--- a/config.go
+++ b/config.go
@@ -10,4 +10,5 @@ func parseConfig(path string) (Config, error) {
 	cfg := defaults()
--- a removed line that looks like a header
-	return load(path)
+++ an added line that looks like a header
+	return cfg, load(path, &cfg)
\ No newline at end of file
diff --git a/new.go b/new.go
new file mode 100644
--- /dev/null
+++ b/new.go
@@ -0,0 +1 @@
+package main
`

// diffKinds maps each line of source to the kind of its first span, or 0.
func diffKinds(source string) []Kind {
	spans := Highlight(source, Diff)
	var kinds []Kind
	start := 0
	for _, line := range strings.Split(source, "\n") {
		kind := Kind(0)
		for _, span := range spans {
			if span.Start == start && span.End > span.Start {
				kind = span.Kind
				break
			}
		}
		kinds = append(kinds, kind)
		start += len(line) + 1
	}
	return kinds
}

func TestDiffLines(t *testing.T) {
	got := diffKinds(gitDiff)
	want := []Kind{Heading, Comment, Heading, Heading, Section, 0, Deleted, Deleted, Inserted, Inserted, Comment,
		Heading, Comment, Heading, Heading, Section, Inserted, 0}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("kinds\n got %v\nwant %v", got, want)
	}
	if !Diff.Valid() {
		t.Fatal("diff is a language")
	}
}

func TestDiffHunkHeaderNamesItsFunctionApart(t *testing.T) {
	line := "@@ -1,2 +1,3 @@ func main() {"
	spans := Highlight(line, Diff)
	if len(spans) != 2 || line[spans[0].Start:spans[0].End] != "@@ -1,2 +1,3 @@" || spans[0].Kind != Section || spans[1].Kind != Comment {
		t.Fatalf("spans %+v", spans)
	}
}

func TestDiffWithoutHeaders(t *testing.T) {
	// An agent's snippet: no file or hunk header at all.
	got := diffKinds("-old line\n+new line\n context")
	if want := []Kind{Deleted, Inserted, 0}; !reflect.DeepEqual(got, want) {
		t.Fatalf("kinds %v, want %v", got, want)
	}
}

func TestDiffUnreadableHunkLastsUntilANonHunkLine(t *testing.T) {
	got := diffKinds("@@ something @@\n--- removed\n+++ added\n context\ndiff --git a/x b/x\n--- a/x")
	if want := []Kind{Section, Deleted, Inserted, 0, Heading, Heading}; !reflect.DeepEqual(got, want) {
		t.Fatalf("kinds %v, want %v", got, want)
	}
}

func TestDiffIncrementalEditsMatchAWholeScan(t *testing.T) {
	var doc Document
	edits := []string{gitDiff, strings.Replace(gitDiff, "@@ -10,4 +10,5 @@", "@@ -10,1 +10,1 @@", 1), strings.Replace(gitDiff, "-\treturn load(path)\n", "", 1), gitDiff}
	for _, source := range edits {
		doc.SetText(source, Diff)
		if got, want := doc.AppendSpans(nil, 0, len(source)), Highlight(source, Diff); !reflect.DeepEqual(got, want) {
			t.Fatalf("incremental diff differs for %q", source)
		}
	}
}
