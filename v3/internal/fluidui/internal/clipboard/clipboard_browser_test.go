//go:build js && wasm

package clipboard

import (
	"errors"
	"strings"
	"syscall/js"
	"testing"
)

func requireBrowserClipboard(t *testing.T) {
	t.Helper()
	if js.Global().Get("navigator").Type() != js.TypeObject {
		t.Skip("requires browser Clipboard API and clipboard permissions")
	}
}

func TestBrowserClipboardTextRoundTrip(t *testing.T) {
	requireBrowserClipboard(t)
	c := New()
	const want = "FluidUI café 世界 👩🏽‍💻\nsecond line"
	if err := c.WriteText(want); err != nil {
		t.Fatal(err)
	}
	got, err := c.ReadText()
	// Windows browsers expose the system clipboard's CRLF convention. The
	// editor normalises it when inserting; clipboard transport preserves it.
	if err != nil || strings.ReplaceAll(got, "\r\n", "\n") != want {
		t.Fatalf("ReadText = %q, %v; want %q", got, err, want)
	}
}

func TestBrowserClipboardHTMLRoundTrip(t *testing.T) {
	requireBrowserClipboard(t)
	c := New()
	if err := c.WriteFormats(map[string][]byte{
		"text/plain": []byte("FluidUI rich text"),
		"text/html":  []byte("<p>FluidUI <strong>rich</strong> text</p>"),
	}); err != nil {
		t.Fatal(err)
	}
	mime, body, err := c.ReadFormats([]string{"application/x-fluidui-rich-document", "text/html", "text/plain"})
	// Browsers may normalise the HTML envelope; semantic markup must survive.
	if err != nil || mime != "text/html" || !strings.Contains(string(body), "<strong>rich</strong>") {
		t.Fatalf("ReadFormats = %q, %q, %v", mime, body, err)
	}
	mime, body, err = c.ReadFormats([]string{"text/plain"})
	if err != nil || mime != "text/plain" || string(body) != "FluidUI rich text" {
		t.Fatalf("plain ReadFormats = %q, %q, %v", mime, body, err)
	}
}

func TestBrowserClipboardRejectsUnsupportedAndOversizedData(t *testing.T) {
	requireBrowserClipboard(t)
	if err := browserWriteFormats(map[string][]byte{"application/x-private": []byte("test")}); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("private-only write = %v", err)
	}
	if err := browserWriteText(strings.Repeat("x", maxClipboardBytes+1)); err == nil {
		t.Fatal("oversized text accepted")
	}
}
