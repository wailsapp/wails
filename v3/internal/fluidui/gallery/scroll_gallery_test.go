package gallery

import (
	"testing"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestScrollGalleryRefreshCompletion(t *testing.T) {
	app := NewUI()
	addWidget(t, app, &Widget{ID: "scrolling", Kind: FlexKind, Flex: &FlexStyle{Direction: Column}})
	addWidget(t, app, &Widget{ID: "scrolling-title", Parent: "scrolling", Kind: LabelKind})
	addWidget(t, app, &Widget{ID: "list", Kind: ScrollAreaKind, Bounds: Rect{0, 0, 200, 120}})
	addWidget(t, app, &Widget{ID: "action-1", Parent: "list", Kind: ButtonKind, Bounds: Rect{10, 10, 100, 36}})
	update := addGalleryScrollRefresh(app)
	gesture(app, ScrollBegin, -240, false)
	gesture(app, ScrollEnd, 0, false)
	s, _ := app.ScrollState("list")
	if !s.Pull.Refreshing {
		t.Fatal("demo never refreshed")
	}
	app.AnimationTime = 1.1
	update()
	s = settleScroll(t, app, "list")
	if s.Pull.Refreshing || s.Overscroll.Y != 0 || byID(app, "action-1").Text != "Refreshed item 01" {
		t.Fatalf("demo did not complete: %+v", s)
	}
}
