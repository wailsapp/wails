//go:build windows

package notifications

import (
	"encoding/xml"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

func TestBuildToastXMLEscapesSupplementaryRunes(t *testing.T) {
	wn := &windowsNotifier{}
	options := NotificationOptions{
		ID:       "emoji-test",
		Title:    "🔔 Alert",
		Body:     "✅ num: 12\n📊 traffic: 1.25 GB\n🕒 2026-12-01",
		ThreadID: "🧩 thread",
	}
	category := &NotificationCategory{
		ID:               "cat",
		HasReplyField:    true,
		ReplyPlaceholder: "💬 Reply...",
		ReplyButtonTitle: "📤 Send",
		Actions: []NotificationAction{
			{ID: "open", Title: "🌐 Open"},
		},
	}

	doc, err := wn.buildToastXML(options, category, "default-args")
	if err != nil {
		t.Fatalf("buildToastXML failed: %v", err)
	}

	if !strings.HasSuffix(strings.TrimSpace(doc), "</toast>") {
		t.Fatalf("expected XML to end with </toast>, got: %q", doc)
	}

	// Ensure rune count matches UTF-16 code unit count so go-ole.NewHString
	// does not truncate the XML string.
	runeCount := utf8.RuneCountInString(doc)
	utf16Count := len(utf16.Encode([]rune(doc)))
	if runeCount != utf16Count {
		t.Fatalf("rune count (%d) != UTF-16 code unit count (%d)", runeCount, utf16Count)
	}

	// Verify the XML parses back to the original emoji strings.
	var parsed toastDoc
	if err := xml.Unmarshal([]byte(doc), &parsed); err != nil {
		t.Fatalf("xml.Unmarshal failed: %v", err)
	}
	if len(parsed.Visual.Binding.Texts) != 2 {
		t.Fatalf("expected 2 text elements, got %d", len(parsed.Visual.Binding.Texts))
	}
	if parsed.Visual.Binding.Texts[0].Value != options.Title {
		t.Errorf("title mismatch: got %q, want %q", parsed.Visual.Binding.Texts[0].Value, options.Title)
	}
	if parsed.Visual.Binding.Texts[1].Value != options.Body {
		t.Errorf("body mismatch: got %q, want %q", parsed.Visual.Binding.Texts[1].Value, options.Body)
	}
	if parsed.Header == nil || parsed.Header.Title != options.ThreadID {
		t.Errorf("header title mismatch: got %+v, want %q", parsed.Header, options.ThreadID)
	}
	if parsed.Actions == nil || len(parsed.Actions.Actions) != 2 {
		t.Fatalf("expected 2 actions, got %+v", parsed.Actions)
	}
	if parsed.Actions.Actions[0].Content != "🌐 Open" {
		t.Errorf("action title mismatch: got %q, want %q", parsed.Actions.Actions[0].Content, "🌐 Open")
	}
	if parsed.Actions.Actions[1].Content != "📤 Send" {
		t.Errorf("reply button title mismatch: got %q, want %q", parsed.Actions.Actions[1].Content, "📤 Send")
	}
	if len(parsed.Actions.Inputs) != 1 || parsed.Actions.Inputs[0].PlaceHolderContent != "💬 Reply..." {
		t.Errorf("reply placeholder mismatch: got %+v", parsed.Actions.Inputs)
	}
}
