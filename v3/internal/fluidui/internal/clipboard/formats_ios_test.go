//go:build ios

package clipboard

import (
	"bytes"
	"testing"

	"github.com/ebitengine/purego/objc"
)

// withTestPasteboard runs action on a pasteboard of the test's own. Outside an
// application the general pasteboard takes writes, but its reads wait for an
// answer only an application gets.
func withTestPasteboard(t *testing.T, action func(board objc.ID)) {
	t.Helper()
	err := withUIPasteboard(func(objc.ID) error {
		board := objc.Send[objc.ID](objc.ID(objc.GetClass("UIPasteboard")), selector("pasteboardWithUniqueName"))
		defer objc.Send[struct{}](objc.ID(objc.GetClass("UIPasteboard")), selector("removePasteboardWithName:"), objc.Send[objc.ID](board, selector("name")))
		action(board)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestIOSClipboardFormats(t *testing.T) {
	formats := map[string][]byte{
		"application/x-fluidui-rich-text+json": []byte(`{"Blocks":[]}`),
		"text/html":                            []byte("<p><strong>雪🙂</strong></p>"),
		"text/plain":                           []byte("雪🙂"),
		"application/x-private":                {0, 1, 2},
	}
	withTestPasteboard(t, func(board objc.ID) {
		if err := writeIOSBoard(board, formats); err != nil {
			t.Fatal(err)
		}
		for name, want := range formats {
			format, data, err := readIOSBoard(board, []string{"text/x-absent", name})
			if err != nil || format != name || !bytes.Equal(data, want) {
				t.Fatalf("%s: format=%q data=%q err=%v", name, format, data, err)
			}
		}
		if format, data, err := readIOSBoard(board, []string{"text/x-absent"}); err != nil || format != "" || data != nil {
			t.Fatalf("absent: format=%q data=%q err=%v", format, data, err)
		}
		// Empty text is text.
		if err := writeIOSBoard(board, map[string][]byte{"text/plain": nil, "text/html": nil}); err != nil {
			t.Fatal(err)
		}
		if format, data, err := readIOSBoard(board, []string{"text/html"}); err != nil || format != "text/html" || len(data) != 0 {
			t.Fatalf("empty html: format=%q data=%q err=%v", format, data, err)
		}
	})
}

// Writes reach the general pasteboard, as an application's copy does.
func TestIOSGeneralPasteboardWrites(t *testing.T) {
	c := New()
	if err := c.WriteText("copied 雪"); err != nil {
		t.Fatal(err)
	}
	if err := c.WriteFormats(map[string][]byte{"text/plain": []byte("a"), "text/html": []byte("<i>a</i>")}); err != nil {
		t.Fatal(err)
	}
}

func TestIOSClipboardRefusesHugePayloads(t *testing.T) {
	if err := writeIOSFormats(map[string][]byte{"text/html": make([]byte, maxClipboardBytes+1)}); err == nil {
		t.Fatal("an oversized payload was written")
	}
}

func TestUniformTypes(t *testing.T) {
	for name, want := range map[string]string{
		"text/plain": "public.utf8-plain-text", "text/html": "public.html", "text/rtf": "public.rtf",
		"text/markdown": "net.daringfireball.markdown", "application/x-fluidui-rich-text+json": "net.fluidui.rich-text.json",
		"a/b": "net.fluidui.clipboard.612f62",
	} {
		if got := uniformType(name); got != want {
			t.Fatalf("%s: %s", name, got)
		}
	}
}

func TestIOSDataBytes(t *testing.T) {
	err := withUIPasteboard(func(objc.ID) error {
		data := objc.ID(objc.GetClass("NSMutableData")).Send(selector("dataWithLength:"), uintptr(maxClipboardBytes+1))
		if _, err := dataBytes(data); err == nil {
			t.Error("an oversized payload was read")
		}
		empty := objc.ID(objc.GetClass("NSData")).Send(selector("data"))
		if got, err := dataBytes(empty); err != nil || got == nil || len(got) != 0 {
			t.Errorf("empty: %q %v", got, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
