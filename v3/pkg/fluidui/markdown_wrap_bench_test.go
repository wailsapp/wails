package fluidui

import (
	"strings"
	"testing"
)

func BenchmarkMarkdownInlineWrap(b *testing.B) {
	for name, text := range map[string]string{
		"plain":      strings.Repeat("An ordinary paragraph of chat text. ", 20),
		"hyphenated": strings.Repeat("A well-known paragraph of chat text. ", 20),
		"cjk":        strings.Repeat("言語は楽しいです。", 40),
	} {
		b.Run(name, func(b *testing.B) {
			spans := []markdownInline{{text: text, linkIndex: -1}}
			b.ReportAllocs()
			for b.Loop() {
				c := &markdownLayoutContext{layout: &markdownLayout{}, measure: tenPerRune}
				c.inline(spans, 0, 0, 400, 14, 21, 400)
			}
		})
	}
}
