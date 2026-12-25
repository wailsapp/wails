//go:build windows

package notifications

import (
	"encoding/xml"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

func TestBuildToastXMLEscapesNonBMPEmojis(t *testing.T) {
	wn := &windowsNotifier{
		appName: "TestApp",
	}

	cases := []struct {
		name  string
		title string
		body  string
		act   string
		reply string
		btn   string
	}{
		{
			name:  "english with emojis and ZWJ sequences",
			title: "🔔 Status Update",
			body:  "✅ 12 tasks finished\n📊 Summary: OK\n🕒 2026-01-01 12:00:00\n👨‍👩‍👧 🇯🇵",
			act:   "🚀 Open",
			reply: "💬 Write a reply...",
			btn:   "📤 Send",
		},
		{
			name:  "chinese with emojis and fullwidth punctuation",
			title: "🔔 状态通知",
			body:  "✅ 测试消息：已完成\n📊 统计：正常 · 🕒 12:00",
			act:   "🚀 打开",
			reply: "💬 请输入回复…",
			btn:   "📤 发送",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := NotificationOptions{
				ID:    "emoji-test",
				Title: tc.title,
				Body:  tc.body,
			}
			cat := &NotificationCategory{
				ID: "test-cat",
				Actions: []NotificationAction{
					{ID: "OPEN", Title: tc.act},
				},
				HasReplyField:    true,
				ReplyPlaceholder: tc.reply,
				ReplyButtonTitle: tc.btn,
			}

			defaultArgs, err := wn.encodePayload(DefaultActionIdentifier, opts)
			if err != nil {
				t.Fatalf("encodePayload failed: %v", err)
			}

			doc, err := wn.buildToastXML(opts, cat, defaultArgs)
			if err != nil {
				t.Fatalf("buildToastXML failed: %v", err)
			}

			// Every rune must stay in the BMP so utf8.RuneCountInString matches
			// the UTF-16 code unit count expected by go-ole.NewHString.
			for _, r := range doc {
				if r > 0xFFFF {
					t.Fatalf("generated toast XML still contains non-BMP rune U+%X", r)
				}
			}
			if gotRunes, gotUTF16 := utf8.RuneCountInString(doc), len(utf16.Encode([]rune(doc))); gotRunes != gotUTF16 {
				t.Fatalf("rune count (%d) != UTF-16 code unit count (%d)", gotRunes, gotUTF16)
			}

			if !strings.Contains(doc, "&#x1F514;") {
				t.Errorf("expected 🔔 to be escaped as &#x1F514;, got:\n%s", doc)
			}
			if !strings.HasSuffix(strings.TrimSpace(doc), "</toast>") {
				t.Errorf("expected XML to end with </toast>, got:\n%s", doc)
			}

			var parsed toastDoc
			if err := xml.Unmarshal([]byte(doc), &parsed); err != nil {
				t.Fatalf("xml.Unmarshal failed: %v\nXML:\n%s", err, doc)
			}
			if len(parsed.Visual.Binding.Texts) != 2 {
				t.Fatalf("expected 2 text elements, got %d", len(parsed.Visual.Binding.Texts))
			}
			if parsed.Visual.Binding.Texts[0].Value != tc.title {
				t.Errorf("decoded title = %q, want %q", parsed.Visual.Binding.Texts[0].Value, tc.title)
			}
			if parsed.Visual.Binding.Texts[1].Value != tc.body {
				t.Errorf("decoded body = %q, want %q", parsed.Visual.Binding.Texts[1].Value, tc.body)
			}
			if parsed.Actions == nil || len(parsed.Actions.Actions) < 2 {
				t.Fatalf("expected actions to be preserved, got %#v", parsed.Actions)
			}
			if parsed.Actions.Actions[0].Content != tc.act {
				t.Errorf("decoded action content = %q, want %q", parsed.Actions.Actions[0].Content, tc.act)
			}
			if parsed.Actions.Inputs[0].PlaceHolderContent != tc.reply {
				t.Errorf("decoded placeholder = %q, want %q", parsed.Actions.Inputs[0].PlaceHolderContent, tc.reply)
			}
		})
	}
}

func TestEscapeNonBMPRunesFastPath(t *testing.T) {
	in := "Plain ASCII & 中文示例 ✅ ⚙️"
	out := escapeNonBMPRunes(in)
	if out != in {
		t.Fatalf("escapeNonBMPRunes(%q) = %q, want unchanged", in, out)
	}
}
