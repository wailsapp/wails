//go:build !production

package fluidui

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/devstate"
)

// The state of an element nobody named comes back after a rebuild, as a named one's
// does: it has the same place, so the same ID.
func TestUnnamedStateComesBackAfterARebuild(t *testing.T) {
	b := newRebuildBroker(t)
	b.next()
	first, ids := windowIDs(t, notes())
	first.keepAcrossRebuild("main")
	var input string
	for _, id := range ids {
		if strings.HasSuffix(id, "/textarea1") {
			input = id
		}
	}
	if input == "" {
		t.Fatalf("no unnamed textarea: %v", ids)
	}
	w, _ := first.Lookup(input)
	w.Text = "kept"

	stop := serveUIThread(t, first)
	b.next()
	stop()
	first.Close()

	second, _ := windowIDs(t, notes())
	devstate.KeepWindow(second, "main")
	for range restoreTries {
		if second.Flush() {
			break
		}
	}
	if w, _ := second.Lookup(input); w == nil || w.Text != "kept" {
		t.Fatalf("%s came back as %+v", input, w)
	}
	b.waitSaid("widget state")
}
