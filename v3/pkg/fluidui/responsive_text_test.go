//go:build linux || darwin || windows

package fluidui

import (
	"strings"
	"testing"
)

func responsiveTextRenderer(t *testing.T, width int, scale float64, theme Theme) *Renderer {
	t.Helper()
	r, err := newTestRenderer(int(float64(width)*scale), int(320*scale), scale, theme)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	r.Clear()
	return r
}

func TestResponsiveTextResizeReflowsAndRetainsSelectionAndScroll(t *testing.T) {
	ui := NewUI()
	area := &Widget{ID: "area", Kind: TextareaKind, Bounds: Rect{20, 20, 180, 100}, Text: strings.Repeat("Width changes these wrapped lines.\n", 12)}
	addWidget(t, ui, area)
	var narrowRows int
	for step, width := range []int{420, 900, 420} {
		r := responsiveTextRenderer(t, width, 2, NeutralDark())
		ui.Draw(r)
		p := area.textPresentation
		if step == 0 {
			narrowRows = len(p.rows)
			ui.setFocus(area, true)
			ui.SetSelection(area.ID, 18, 6)
			ui.Draw(r)
			ui.Wheel(60, 50, 0, 40)
		} else {
			if area.selectionAnchor != 18 || area.cursor != 6 {
				t.Fatal("breakpoint resize changed rune selection")
			}
			if p.scrollY != 40 {
				t.Fatalf("breakpoint resize moved scroll offset to %g", p.scrollY)
			}
		}
		if width == 900 && len(p.rows) >= narrowRows {
			t.Fatal("smaller desktop font did not reduce wrapped row count")
		}
		if step == 2 && len(p.rows) != narrowRows {
			t.Fatal("narrow resize did not restore original wrapping")
		}
		wantRows := r.WrapText(area.Text, area.Bounds.W-26, p.fontSize, 400)
		if len(p.rows) != len(wantRows) {
			t.Fatal("resized renderer and cached model disagree on wrapping")
		}
		// Cached geometry must remain usable after the old native surface closes.
		row := p.rows[2]
		pointX := area.Bounds.X + 13 + row.x(row.start+2)
		pointY := area.Bounds.Y + 9 + 2.5*p.lineHeight - p.scrollY
		r.Close()
		if got := ui.textCaretAt(area, pointX, pointY); got != row.start+2 {
			t.Fatalf("closed-renderer cached hit=%d want%d", got, row.start+2)
		}
	}
}

func TestResponsiveTextareaCaretRevealUsesActiveLineHeight(t *testing.T) {
	for _, width := range []int{420, 900} {
		r := responsiveTextRenderer(t, width, 1, NeutralLight())
		ui := NewUI()
		area := &Widget{ID: "area", Kind: TextareaKind, Bounds: Rect{20, 20, 280, 100}, Text: strings.Repeat("line\n", 12)}
		addWidget(t, ui, area)
		ui.Draw(r)
		ui.setFocus(area, true)
		ui.KeyDownWithModifiers(KeyEnd, Modifiers{Control: true})
		ui.Draw(r)
		p := area.textPresentation
		lineHeight := 20.
		if width < 768 {
			lineHeight = 24
		}
		want := float64(len(p.rows))*lineHeight - (area.Bounds.H - 18)
		if p.scrollY != want {
			t.Fatalf("viewport%d ending-caret scroll=%g want%g", width, p.scrollY, want)
		}
		ui.KeyDown(KeyUp, false)
		if p.rowAt(area.cursor) != len(p.rows)-2 {
			t.Fatal("vertical navigation did not use preceding visual row")
		}
		ui.KeyDownWithModifiers(KeyHome, Modifiers{Control: true})
		if p.scrollY != 0 {
			t.Fatal("Home did not return to top after responsive scroll")
		}
	}
}
