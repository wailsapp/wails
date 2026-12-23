package fluidui

import (
	"context"
	"strings"
	"testing"
)

func TestDiffGutterFitsItsNumbers(t *testing.T) {
	added, err := CompareText(context.Background(), "", "package main\n\nfunc main() {}\n")
	if err != nil {
		t.Fatal(err)
	}
	text, _, _, err := diffDocument(added)
	if err != nil {
		t.Fatal(err)
	}
	if first := strings.SplitN(text, "\n", 2)[0]; first != "1 + package main" {
		t.Fatalf("a new file's rows should have no old-number column: %q", first)
	}
	var before, after strings.Builder
	for i := range 120 {
		before.WriteString("line\n")
		after.WriteString("line\n")
		if i == 110 {
			after.WriteString("inserted\n")
		}
	}
	changed, err := CompareText(context.Background(), before.String(), after.String())
	if err != nil {
		t.Fatal(err)
	}
	text, _, _, _ = diffDocument(changed)
	for _, row := range strings.Split(text, "\n") {
		if strings.HasSuffix(row, "inserted") {
			if row != "    112 + inserted" {
				t.Fatalf("inserted row = %q", row)
			}
		}
		if strings.HasPrefix(row, "  1   1 ") {
			return
		}
	}
	t.Fatalf("three-digit columns: first rows %q", strings.SplitN(text, "\n", 3)[:2])
}

func TestDiffMarksAMissingFinalNewlineOnlyWhenItChanged(t *testing.T) {
	for _, c := range []struct {
		before, after string
		marked        bool
	}{
		{"", "new file\nwithout a final newline", false},
		{"a\nb", "a\nc", false},
		{"a\nb\n", "a\nb\nc", true},
		{"a\nb", "a\nb\n", true},
	} {
		d, err := CompareText(context.Background(), c.before, c.after)
		if err != nil {
			t.Fatal(err)
		}
		text, _, _, _ := diffDocument(d)
		if got := strings.Contains(text, "[no final newline]"); got != c.marked {
			t.Errorf("%q -> %q: marked %v, want %v\n%s", c.before, c.after, got, c.marked, text)
		}
	}
}
