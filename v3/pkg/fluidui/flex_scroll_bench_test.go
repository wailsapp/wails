package fluidui

import (
	"fmt"
	"strings"
	"testing"
)

// BenchmarkLayoutScrolledHistory lays out a long chat after a scroll, the frame
// in which only the offset has changed (#6858).
func BenchmarkLayoutScrolledHistory(b *testing.B) {
	for _, count := range []int{50, 500, 2000} {
		b.Run(fmt.Sprintf("messages=%d", count), func(b *testing.B) {
			ui := NewUI()
			window := Rect{W: 1120, H: 800}
			messages := make([]Element, count)
			for i := range messages {
				messages[i] = NewMarkdownView(MarkdownViewOptions{
					Text: strings.Repeat("Some **Markdown** text with `code`. ", 20), AutoHeight: true,
				}).ID(fmt.Sprintf("m%d", i))
			}
			if _, err := ui.AddMessageScroller(MessageScrollerOptions{ID: "chat", Messages: messages,
				Flex: &FlexStyle{Width: Percent(100), Height: Percent(100)}}); err != nil {
				b.Fatal(err)
			}
			if err := ui.Layout(window); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			y := 0
			for b.Loop() {
				y = (y + 40) % 2000
				if err := ui.ScrollTo("chat::viewport", 0, float64(y)); err != nil {
					b.Fatal(err)
				}
				if err := ui.Layout(window); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
