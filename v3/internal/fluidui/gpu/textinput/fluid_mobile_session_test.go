//go:build !js

package textinput

import "testing"

// A mobile host's editor reports on its own thread: the session that receives an
// edit can have replaced the one it was diffed against, whose text was longer.
func TestSessionKeepsAStaleEditInsideItsText(t *testing.T) {
	for _, tc := range []struct {
		name, before, after string
		start, end          int
		wantBefore          string
		wantAfter           string
	}{
		{"past the end", "", "", 1, 1, "", ""},
		{"beyond both", "ab", "", 5, 9, "ab", ""},
		{"inside a character", "雪", "x", 1, 2, "", "x"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := orderedTestSession(t, tc.before, tc.after, textInputState{Text: "y", CommitKind: commitRegular, ReplacementStartInBytes: tc.start, ReplacementEndInBytes: tc.end})
			if err := s.Update(); err != nil {
				t.Fatal(err)
			}
			if !s.IsCommitted() {
				t.Fatal("the edit was not committed")
			}
			before, after := s.Commit().SurroundingText()
			if before != tc.wantBefore || after != tc.wantAfter {
				t.Fatalf("surrounding text %q %q, want %q %q", before, after, tc.wantBefore, tc.wantAfter)
			}
		})
	}
}
