//go:build linux && !android

package application

// Browser and file manager launches, with PATH pointing only at stand-in
// scripts so that nothing real can be opened.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mgrFakeOpeners installs xdg-open and xdg-mime stand-ins and returns the
// directory and a function that reads what xdg-open was given.
func mgrFakeOpeners(t *testing.T) (string, func() string) {
	t.Helper()
	dir := t.TempDir()
	out := filepath.Join(dir, "opened")
	scripts := map[string]string{
		// Written in one step so that a reader never sees a partial line.
		"xdg-open": "#!/bin/sh\nprintf '%s;' \"$1\" >> '" + out + "'\n",
		"xdg-mime": "#!/bin/sh\nexit 1\n",
	}
	for name, script := range scripts {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	return dir, func() string {
		data, _ := os.ReadFile(out)
		return string(data)
	}
}

func TestHeadlessMgrBrowser(t *testing.T) {
	h := newHarness(t)
	_, opened := mgrFakeOpeners(t)
	if err := h.app.Browser.OpenURL("https://example.invalid/x"); err != nil {
		t.Fatal(err)
	}
	mgrEventually(t, "OpenURL", func() bool { return opened() == "https://example.invalid/x;" })
	// OpenFile passes the path through unchecked.
	if err := h.app.Browser.OpenFile("/no/such/file"); err != nil {
		t.Fatal(err)
	}
	mgrEventually(t, "OpenFile", func() bool { return strings.HasSuffix(opened(), ";/no/such/file;") })

	t.Setenv("PATH", t.TempDir())
	if err := h.app.Browser.OpenURL("https://example.invalid"); err == nil {
		t.Error("expected an error without xdg-open")
	}
}

func TestHeadlessMgrFileManager(t *testing.T) {
	h := newHarness(t)
	dir, opened := mgrFakeOpeners(t)
	if err := h.app.Env.OpenFileManager(dir, false); err != nil {
		t.Fatal(err)
	}
	if got := opened(); got != dir+";" {
		t.Errorf("opened %q", got)
	}
	if err := h.app.Env.OpenFileManager(filepath.Join(dir, "absent"), true); err == nil {
		t.Error("expected an error for a missing path")
	}
}
