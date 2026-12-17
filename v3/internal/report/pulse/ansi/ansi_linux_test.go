//go:build linux

package ansi

import (
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

func TestTerminal(t *testing.T) {
	f, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("no pty: %v", err)
	}
	defer f.Close()
	if !IsTerminal(f) {
		t.Fatal("pty not detected")
	}
	for _, c := range []struct{ set, want uint16 }{{0, 80}, {123, 123}} {
		if err := unix.IoctlSetWinsize(int(f.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: c.set, Row: 40}); err != nil {
			t.Fatal(err)
		}
		if cols, _ := TermSize(f); cols != int(c.want) {
			t.Errorf("cols = %d, want %d", cols, c.want)
		}
	}
}
