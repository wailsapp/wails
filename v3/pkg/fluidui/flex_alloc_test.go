package fluidui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

var historyWindow = Rect{W: 1120, H: 800}

// history is a chat of count Markdown messages, scrolled to the latest.
func history(t testing.TB, count int, onChange func(MessageScrollerState)) (*UI, *MessageScroller) {
	t.Helper()
	ui := NewUI()
	messages := make([]Element, count)
	for i := range messages {
		messages[i] = NewMarkdownView(MarkdownViewOptions{
			Text: strings.Repeat("Some **Markdown** text with `code`. ", 20), AutoHeight: true,
		}).ID(fmt.Sprintf("m%d", i))
	}
	scroller, err := ui.AddMessageScroller(MessageScrollerOptions{
		ID: "chat", Messages: messages, Follow: true, OnChange: onChange,
		Flex: &FlexStyle{Width: Percent(100), Height: Percent(100)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(historyWindow); err != nil {
		t.Fatal(err)
	}
	return ui, scroller
}

// A frame of a long history must not allocate several times for every message.
func TestScrollingLongHistoryAllocations(t *testing.T) {
	const count = 200
	ui, scroller := history(t, count, nil)
	end := scroller.State().Offset.Y
	step := 0
	allocations := testing.AllocsPerRun(50, func() {
		step++
		if err := ui.ScrollTo("chat::viewport", 0, end-float64(step%2*40)); err != nil {
			t.Fatal(err)
		}
		if err := ui.Layout(historyWindow); err != nil {
			t.Fatal(err)
		}
	})
	if perMessage := allocations / count; perMessage > 5 {
		t.Fatalf("a scrolled frame made %.1f allocations per message, want at most 5", perMessage)
	}
}

// The IDs given to OnChange and State belong to the caller.
func TestMessageScrollerStateIDsAreCopies(t *testing.T) {
	var reported []MessageScrollerState
	ui, scroller := history(t, 3, func(s MessageScrollerState) { reported = append(reported, s) })
	if len(reported) == 0 {
		t.Fatal("no state was reported")
	}
	reported[len(reported)-1].MessageIDs[0] = "changed"
	scroller.State().MessageIDs[1] = "changed"
	if got, want := scroller.State().MessageIDs, []string{"m0", "m1", "m2"}; !slices.Equal(got, want) {
		t.Fatalf("message IDs = %v, want %v", got, want)
	}
	before := len(reported)
	if err := ui.Layout(historyWindow); err != nil {
		t.Fatal(err)
	}
	if len(reported) != before {
		t.Fatal("an unchanged layout reported a change")
	}
}

func BenchmarkMessageHistoryScroll(b *testing.B) {
	for _, count := range []int{50, 500, 2000} {
		b.Run(fmt.Sprintf("messages=%d", count), func(b *testing.B) {
			ui, scroller := history(b, count, nil)
			end := scroller.State().Offset.Y
			step := 0
			b.ReportAllocs()
			for b.Loop() {
				step = (step + 40) % 2000
				if err := ui.ScrollTo("chat::viewport", 0, end-float64(step)); err != nil {
					b.Fatal(err)
				}
				if err := ui.Layout(historyWindow); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
