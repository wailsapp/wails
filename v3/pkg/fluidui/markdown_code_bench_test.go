package fluidui

import (
	"fmt"
	"strings"
	"testing"
)

// markdownCodeDocument ends in an open code block of n different lines of about 80
// characters.
func markdownCodeDocument(n int) string {
	var b strings.Builder
	b.WriteString("Here is the code.\n\n```go\n")
	for i := range n {
		fmt.Fprintf(&b, "\tif err := store.Put(ctx, \"item-%05d\", value%d); err != nil { return err } // %d\n", i, i%97, i*7919)
	}
	return b.String()
}

// BenchmarkMarkdownCode lays out a long code block after a line is added to it, and
// at another width.
func BenchmarkMarkdownCode(b *testing.B) {
	for _, lines := range []int{1000, 4000} {
		text := markdownCodeDocument(lines)
		mount := func(b *testing.B) (*MarkdownView, func(width float64)) {
			r, err := newTestRenderer(900, 600, 1, NeutralLight())
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(r.Close)
			ui := NewUI()
			ui.SetRendererMeasurer(r)
			var view *MarkdownView
			if err := ui.AddTree(idNewMarkdownView("md", MarkdownViewOptions{Text: text, AutoHeight: true}).Into(&view)); err != nil {
				b.Fatal(err)
			}
			layout := func(width float64) {
				if err := ui.Layout(Rect{W: width, H: 600}); err != nil {
					b.Fatal(err)
				}
			}
			layout(700)
			b.ReportAllocs()
			return view, layout
		}
		b.Run(fmt.Sprintf("append/%d", lines), func(b *testing.B) {
			view, layout := mount(b)
			for i := 0; b.Loop(); i++ {
				if err := view.SetText(text + "\tnext := " + strings.Repeat("x", i%40) + "\n"); err != nil {
					b.Fatal(err)
				}
				layout(700)
			}
		})
		b.Run(fmt.Sprintf("resize/%d", lines), func(b *testing.B) {
			_, layout := mount(b)
			for i := 0; b.Loop(); i++ {
				layout(400 + float64(i%300)) // another width each time
			}
		})
	}
}
