package fluidui

import (
	"math"
	"testing"
)

func anchoredResizeFixture(t *testing.T, enabled bool) *UI {
	t.Helper()
	app := NewUI()
	lead := idNewFlex("lead", FlexStyle{Wrap: Wrap, Width: Percent(100)},
		idNewInput("a", InputProps{Value: "Retained edit"}).WithFlex(FlexStyle{Width: Px(150), Height: Px(100), NoShrink: true}),
		idNewText("b", "B", TextProps{}).WithFlex(FlexStyle{Width: Px(150), Height: Px(100), NoShrink: true}))
	content := idNewFlex("content", FlexStyle{Direction: Column, Width: Percent(100)}, lead,
		idNewText("anchor", "Reading here", TextProps{}).WithFlex(FlexStyle{Height: Px(100), NoShrink: true}),
		idNewText("tail", "More content", TextProps{}).WithFlex(FlexStyle{Height: Px(1000), NoShrink: true}))
	root := idNewScrollArea("page", ScrollAreaProps{}, content).WithFlex(FlexStyle{Width: Percent(100), Height: Percent(100)})
	root.Widget.ScrollArea = &ScrollAreaOptions{AnchorOnResize: enabled}
	if err := app.AddTree(idNewFlex("shell", FlexStyle{Direction: Column}, root)); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, app, 400, 120)
	if err := app.ScrollTo("page", 0, 120); err != nil {
		t.Fatal(err)
	}
	return app
}

func TestResizeScrollAnchorPreservesVisibleContent(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		app := anchoredResizeFixture(t, enabled)
		before, _ := app.Bounds("anchor")
		layoutAt(t, app, 200, 120)
		after, _ := app.Bounds("anchor")
		want := 120.
		if enabled {
			want = 220
		}
		if got := app.byID["page"].ScrollY; math.Abs(got-want) > .001 {
			t.Fatalf("enabled=%t offset=%g want=%g before=%+v after=%+v", enabled, got, want, before, after)
		}
		if enabled && math.Abs(before.Y-after.Y) > .001 {
			t.Fatalf("anchor moved: %+v -> %+v", before, after)
		}
		layoutAt(t, app, 400, 120)
		if got := app.byID["page"].ScrollY; math.Abs(got-120) > .001 {
			t.Fatalf("return resize offset=%g", got)
		}
	}
}

func TestResizeScrollAnchorPreservesGesture(t *testing.T) {
	app := anchoredResizeFixture(t, true)
	app.HandleScroll(ScrollInput{X: 10, Y: 10, DeltaY: 5, Precise: true})
	gesture := app.scrollGesture
	page := app.byID["page"]
	before := page.ScrollY
	target := page.scrollMotion.y.target
	page.scrollMotion.y.velocity = 70
	layoutAt(t, app, 200, 120)
	if app.scrollGesture != gesture || gesture.blocked || page.scrollMotion.y.velocity != 70 {
		t.Fatal("resize cancelled active gesture or velocity")
	}
	if math.Abs(page.ScrollY-before-100) > .001 || math.Abs(page.scrollMotion.y.target-target-100) > .001 {
		t.Fatal("resize did not shift offset and destination together")
	}
	before = page.ScrollY
	if !app.HandleScroll(ScrollInput{X: 10, Y: 10, DeltaY: 5, Precise: true}) || page.ScrollY == before {
		t.Fatal("next scroll delta was lost")
	}
}

func TestResizeScrollAnchorLeavesTopAndOrdinaryReflowAlone(t *testing.T) {
	app := anchoredResizeFixture(t, true)
	_ = app.ScrollTo("page", 0, 0)
	layoutAt(t, app, 200, 120)
	if app.byID["page"].ScrollY != 0 {
		t.Fatal("resize moved page from top")
	}
	_ = app.ScrollTo("page", 0, 240)
	app.byID["lead"].Hidden = true
	layoutAt(t, app, 200, 120)
	if app.byID["page"].ScrollY != 240 {
		t.Fatal("ordinary reflow changed explicit offset")
	}
}

func TestResizeScrollAnchorRespectsExplicitScrollDuringLayout(t *testing.T) {
	app := anchoredResizeFixture(t, true)
	app.byID["content"].component = &componentHooks{afterLayout: func(app *UI, _ *Widget) { _ = app.ScrollTo("page", 0, 300) }}
	layoutAt(t, app, 200, 120)
	if app.byID["page"].ScrollY != 300 {
		t.Fatal("anchor overrode explicit layout callback scroll")
	}
}

func TestResizeScrollAnchorTreatsNestedViewportAsOneItem(t *testing.T) {
	app := anchoredResizeFixture(t, true)
	nested := app.byID["anchor"]
	nested.Kind = ScrollAreaKind
	nested.ContentHeight = 600
	nested.ScrollY = 160
	if err := app.Add(&Widget{ID: "nested-child", Parent: nested.ID, Kind: TextKind, Bounds: Rect{Y: 180, W: 80, H: 20}}); err != nil {
		t.Fatal(err)
	}
	before, _ := app.Bounds(nested.ID)
	layoutAt(t, app, 200, 120)
	after, _ := app.Bounds(nested.ID)
	if math.Abs(after.Y-before.Y) > .001 || nested.ScrollY != 160 {
		t.Fatalf("nested reading position changed: %+v -> %+v, offset=%g", before, after, nested.ScrollY)
	}
}

func TestResizeScrollAnchorWithHostPublishedViewport(t *testing.T) {
	app := anchoredResizeFixture(t, true)
	app.Viewport = Rect{W: 200, H: 120}
	layoutAt(t, app, 200, 120)
	if app.byID["page"].ScrollY != 220 {
		t.Fatal("host viewport publication suppressed resize anchoring")
	}
}

func TestResizeScrollAnchorDoesNotRevealOffscreenFocus(t *testing.T) {
	app := anchoredResizeFixture(t, true)
	if err := app.Focus("a"); err != nil {
		t.Fatal(err)
	}
	_ = app.ScrollTo("page", 0, 120)
	layoutAt(t, app, 200, 120)
	if app.Focused() != "a" || app.byID["page"].ScrollY != 220 || app.byID["a"].Text != "Retained edit" {
		t.Fatal("resize followed focus or changed the editor")
	}
}
