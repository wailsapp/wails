package main

import (
	"regexp"
	"strings"
	"testing"
)

var repeatedSGR = regexp.MustCompile(`(\x1b\[[0-9;]*m)(\x1b\[[0-9;]*m)`)

func TestFooterPlainHasNoEscapes(t *testing.T) {
	got := footerText(true)
	if strings.Contains(got, "\x1b") {
		t.Fatalf("plain footer contains escape sequences: %q", got)
	}
	if !strings.Contains(got, "wails3 docs") || !strings.Contains(got, "wails3 sponsor") {
		t.Fatalf("plain footer lost its text: %q", got)
	}
}

func TestFooterStyledNeverDoubled(t *testing.T) {
	got := footerText(false)
	for _, m := range repeatedSGR.FindAllStringSubmatch(got, -1) {
		if m[1] == m[2] && m[1] != "\x1b[0m" {
			t.Fatalf("style applied twice: %q in %q", m[1], got)
		}
	}
}
