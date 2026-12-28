package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/componentref"
)

// TestPagesAreCurrent holds that the committed reference pages are what the
// examples and package ui's documentation make now. After changing either, run
// go run ./internal/fluidui/cmd/componentref (with -no-pictures when only text
// changed).
func TestPagesAreCurrent(t *testing.T) {
	// Git on Windows may check the pages out with CRLF; the generator writes LF.
	lf := func(data []byte) string { return strings.ReplaceAll(string(data), "\r\n", "\n") }
	api, err := loadAPI("../../../../pkg/fluidui")
	if err != nil {
		t.Fatal(err)
	}
	docs := "../../../../../docs/mpress"
	if got, err := os.ReadFile(filepath.Join(docs, pageDir, "index.md")); err != nil || lf(got) != string(indexPage()) {
		t.Errorf("the components index is out of date: run go run ./internal/fluidui/cmd/componentref -no-pictures")
	}
	nav, err := os.ReadFile(filepath.Join(docs, "content", "_nav.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if updated, err := updateNav(lf(nav)); err != nil || updated != lf(nav) {
		t.Errorf("_nav.yaml is out of date (%v): run go run ./internal/fluidui/cmd/componentref -no-pictures", err)
	}
	for _, e := range componentref.Entries() {
		want, err := renderPage(docs, e, api)
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(docs, pageDir, e.ID+".md"))
		if err != nil {
			t.Fatalf("%s: %v (run the generator)", e.ID, err)
		}
		if lf(got) != string(want) {
			t.Errorf("%s: the page is out of date: run go run ./internal/fluidui/cmd/componentref -no-pictures", e.ID)
		}
		for _, theme := range []string{"light", "dark"} {
			if _, err := os.Stat(filepath.Join(docs, pictureDir, e.ID+"-"+theme+".webp")); err != nil {
				t.Errorf("%s: no %s picture: run the generator", e.ID, theme)
			}
		}
	}
}
