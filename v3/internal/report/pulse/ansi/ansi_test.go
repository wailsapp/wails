package ansi

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSequencesGolden(t *testing.T) {
	var b strings.Builder
	for _, s := range []string{
		CSI, Reset, ClearLine, ClearBelow, HideCursor, ShowCursor, SyncBegin, SyncEnd,
		Up(-1), Up(0), Up(3), Down(-1), Down(0), Down(2), EraseLines(-1), EraseLines(0), EraseLines(1), EraseLines(3),
		Style("", "x"), Style(Bold(), "x"), Sgr(), Sgr(AttrBold), Sgr(AttrBold, AttrFaint), Bold(), Faint(),
	} {
		fmt.Fprintf(&b, "%q\n", s)
	}
	path := filepath.Join("testdata", "golden", "sequences.golden")
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ReplaceAll(string(want), "\r\n", "\n") != b.String() {
		t.Errorf("sequences changed:\n%s", b.String())
	}
}

func TestNonTerminal(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "f"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	for _, f := range []*os.File{nil, file} {
		if IsTerminal(f) {
			t.Error("reported a terminal")
		}
		if cols, rows := TermSize(f); cols != 80 || rows != 24 {
			t.Errorf("size = %dx%d", cols, rows)
		}
	}
}
