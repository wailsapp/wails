package fluidui

import (
	"strings"
	"testing"
)

func TestATallTextareaHasAScrollbarToDrag(t *testing.T) {
	app := NewUI()
	editor := idNewTextarea("code", TextareaProps{Value: strings.Repeat("line\n", 200), LineNumbers: true}).WithBounds(Rect{X: 10, Y: 10, W: 300, H: 200})
	if err := app.AddTree(editor); err != nil {
		t.Fatal(err)
	}
	w, _ := app.Lookup("code")
	track, thumb, ok := app.textScrollThumb(w)
	if !ok || thumb.H >= track.H || thumb.Y != track.Y {
		t.Fatalf("track %v thumb %v ok %v", track, thumb, ok)
	}
	// Dragging the thumb to the bottom scrolls to the end, and the caret stays put.
	_, before, _ := app.Selection("code")
	app.PointerDown(thumb.X+thumb.W/2, thumb.Y+thumb.H/2)
	app.PointerMove(thumb.X+thumb.W/2, track.Y+track.H+50)
	app.PointerUp(thumb.X+thumb.W/2, track.Y+track.H+50)
	p := app.textPresentationFor(w)
	if end := float64(len(p.rows))*p.lineHeight - p.contentHeight(w); p.scrollY < end-.5 {
		t.Fatalf("scrolled to %v of %v", p.scrollY, end)
	}
	if _, caret, _ := app.Selection("code"); caret != before {
		t.Fatalf("dragging the thumb moved the caret to %d", caret)
	}
	if _, after, _ := app.textScrollThumb(w); after.Y+after.H < track.Y+track.H-.5 {
		t.Fatalf("the thumb is at %v, not the track's end", after)
	}
	// A press on the track's top jumps there.
	app.PointerDown(track.X+track.W/2, track.Y+2)
	app.PointerUp(track.X+track.W/2, track.Y+2)
	if p.scrollY > 1 {
		t.Fatalf("a press at the top left the text scrolled %v", p.scrollY)
	}
	// Short text has none.
	short := idNewTextarea("short", TextareaProps{Value: "one\ntwo"}).WithBounds(Rect{X: 10, Y: 300, W: 300, H: 200})
	if err := app.AddTree(short); err != nil {
		t.Fatal(err)
	}
	if s, _ := app.Lookup("short"); func() bool { _, _, ok := app.textScrollThumb(s); return ok }() {
		t.Fatal("text that fits shows a scrollbar")
	}
}
