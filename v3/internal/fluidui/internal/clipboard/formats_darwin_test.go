//go:build darwin && !ios

package clipboard

import (
	"github.com/ebitengine/purego/objc"
	"testing"
)

// A unique pasteboard exercises NSPasteboard bytes without modifying the user's
// general clipboard. Production read/write primitives are shared below.
func TestMacClipboardFormats(t *testing.T) {
	err := withPasteboard(func(_ objc.ID) error {
		board := objc.Send[objc.ID](objc.ID(objc.GetClass("NSPasteboard")), selector("pasteboardWithUniqueName"))
		defer objc.Send[struct{}](board, selector("releaseGlobally"))
		formats := map[string][]byte{"application/x-fluidui-rich-text+json": []byte(`{"Blocks":[]}`), "text/html": []byte("<p><strong>雪🙂</strong></p>"), "text/plain": []byte("雪🙂")}
		if err := writeMacBoard(board, formats); err != nil {
			return err
		}
		for name, want := range formats {
			format, data, err := readMacBoard(board, []string{name})
			if err != nil || format != name || string(data) != string(want) {
				t.Fatalf("native format %s: %s %q %v", name, format, data, err)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
