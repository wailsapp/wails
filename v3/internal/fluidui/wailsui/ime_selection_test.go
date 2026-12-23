package wailsui

import (
	"testing"
	"unicode/utf16"
)

func TestHostedIMESelectionUsesVirtualUTF16Coordinates(t *testing.T) {
	var s hostedIMESelection
	// The original application selection is excluded from the virtual document.
	// Only the prefix's UTF-16 length precedes the replacement/preedit.
	prefix := len(utf16.Encode([]rune("A😀")))
	s.begin(prefix, true)
	if !s.active || s.start != 3 || s.length != 0 {
		t.Fatalf("insertion state = %+v", s)
	}
	s.mark(len(utf16.Encode([]rune("😀é"))), 2, 2)
	if s.caret != 3 || s.marked != 4 || s.start != 5 || s.length != 2 {
		t.Fatalf("marked state = %+v", s)
	}
	s.commit(len(utf16.Encode([]rune("日本"))))
	if s.caret != 5 || s.start != 5 || s.length != 0 || s.marked != 0 {
		t.Fatalf("committed state = %+v", s)
	}
	s.begin(0, false)
	s.mark(4, 1, 2)
	s.commit(2)
	if s != (hostedIMESelection{}) {
		t.Fatalf("ended session revived: %+v", s)
	}
}

func TestHostedIMESelectionClampsAndCancels(t *testing.T) {
	var s hostedIMESelection
	s.begin(-10, true)
	s.mark(3, ^uintptr(0), ^uintptr(0))
	if s.start != 3 || s.length != 0 || s.marked != 3 {
		t.Fatalf("untrusted marked range was not clamped: %+v", s)
	}
	s.unmark()
	if s.start != 0 || s.length != 0 || s.marked != 0 || !s.active {
		t.Fatalf("cancel lost original insertion: %+v", s)
	}
	s.begin(maxIMEIndex, true)
	s.mark(10, 10, 10)
	s.commit(10)
	if s.start != maxIMEIndex || s.length != 0 || s.marked != 0 {
		t.Fatalf("range overflow: %+v", s)
	}
	s.begin(7, true)
	if s.caret != 7 || s.start != 7 || s.length != 0 || s.marked != 0 {
		t.Fatalf("new session retained composition state: %+v", s)
	}
}
