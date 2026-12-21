package fluidui

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestPopoverPlacementMatchesBrowserFixtures(t *testing.T) {
	data, err := os.ReadFile("testdata/popover-placement.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name      string
		Anchor    Rect
		Options   PopoverOptions
		Direction Direction
		Want      Rect
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			ui := NewUI()
			tc.Options.AnchorID = "anchor"
			anchor := idButton("anchor", "Open").WithBounds(tc.Anchor)
			popup := idNewPopover("popup", PopoverProps{Options: tc.Options}).WithBounds(Rect{W: 200, H: 100})
			if err := ui.AddTree(idNewDirection("direction", tc.Direction, anchor, popup)); err != nil {
				t.Fatal(err)
			}
			// The reference fixture uses an absolutely positioned anchor.
			ui.Viewport = Rect{W: 320, H: 300}
			if err := ui.OpenOverlay("popup"); err != nil {
				t.Fatal(err)
			}
			if got, _ := ui.Bounds("popup"); got != tc.Want {
				t.Fatalf("placement=%+v want=%+v", got, tc.Want)
			}
		})
	}
}

func TestPopoverFollowsScrollAndViewportResize(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{40, 30, 250, 150}, ContentHeight: 500})
	addWidget(t, ui, &Widget{ID: "anchor", Parent: "scroll", Kind: ButtonKind, Bounds: Rect{80, 100, 80, 30}})
	popup := &Widget{ID: "popup", Kind: PopoverKind, Bounds: Rect{W: 200, H: 100}, Popover: &PopoverOptions{AnchorID: "anchor"}}
	addWidget(t, ui, popup)
	clicks := 0
	addWidget(t, ui, &Widget{ID: "inside", Parent: popup.ID, Kind: ButtonKind, Bounds: Rect{17, 70, 100, 20}, OnEvent: func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}})
	if err := ui.Layout(Rect{W: 400, H: 400}); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenOverlay(popup.ID); err != nil {
		t.Fatal(err)
	}
	before, _ := ui.Bounds(popup.ID)
	if err := ui.ScrollTo("scroll", 0, 60); err != nil {
		t.Fatal(err)
	}
	after, _ := ui.Bounds(popup.ID)
	if after.X != before.X || after.Y != before.Y-60 || popup.Parent != "scroll" {
		t.Fatalf("scroll placement: before=%+v after=%+v parent=%q", before, after, popup.Parent)
	}
	if err := ui.Layout(Rect{W: 210, H: 130}); err != nil {
		t.Fatal(err)
	}
	resized, _ := ui.Bounds(popup.ID)
	if resized != (Rect{10, -34, 200, 100}) {
		t.Fatalf("resize did not flip and shift: %+v", resized)
	}
	if ui.byID["scroll"].ScrollY != 60 {
		t.Fatal("resize changed the anchor's scroll offset")
	}
	if err := ui.Layout(Rect{W: 400, H: 400}); err != nil {
		t.Fatal(err)
	}
	child, _ := ui.Bounds("inside")
	if child.X != after.X+17 || child.Y != after.Y+70 {
		t.Fatalf("child inherited scroll a second time: %+v", child)
	}
	if hit := ui.hit(child.X+5, child.Y+17); hit == nil || hit.ID != "inside" {
		t.Fatal("popup child hit testing does not match its anchored bounds")
	}
	ui.PointerDown(child.X+5, child.Y+17)
	ui.PointerUp(child.X+5, child.Y+17)
	if clicks != 1 {
		t.Fatal("ancestor scroll clipping blocked the popup's visible child")
	}
}

func TestPopoverNestedAnchorAndAutoContentSize(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 800, H: 600}
	outer := idPopover("outer").WithBounds(Rect{80, 90, 400, 300})
	outer = outer.WithChildren(idButton("anchor", "Open").WithBounds(Rect{20, 40, 80, 30}),
		idPopover("inner", idInput("field").WithBounds(Rect{17, 17, 100, 36})).Anchor("anchor").PopoverAlign(PopoverStart))
	if err := ui.AddTree(outer); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"outer", "inner"} {
		if err := ui.OpenOverlay(id); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := ui.Bounds("inner"); got != (Rect{100, 164, 288, 70}) {
		t.Fatalf("nested auto-sized popup: %+v", got)
	}
	if got, _ := ui.Bounds("field"); got != (Rect{117, 181, 100, 36}) {
		t.Fatalf("nested child: %+v", got)
	}
}

func TestPopoverAnchorAvailability(t *testing.T) {
	for _, action := range []string{"hidden", "disabled", "removed"} {
		t.Run(action, func(t *testing.T) {
			ui := NewUI()
			anchor := &Widget{ID: "anchor", Kind: ButtonKind, Bounds: Rect{40, 50, 80, 30}}
			popup := &Widget{ID: "popup", Kind: PopoverKind, Bounds: Rect{W: 200, H: 100}, Popover: &PopoverOptions{AnchorID: anchor.ID}}
			addWidget(t, ui, anchor)
			addWidget(t, ui, popup)
			if err := ui.OpenOverlay(popup.ID); err != nil {
				t.Fatal(err)
			}
			switch action {
			case "hidden":
				anchor.Hidden = true
			case "disabled":
				anchor.Disabled = true
			case "removed":
				if err := ui.Remove(anchor.ID); err != nil {
					t.Fatal(err)
				}
			}
			if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
				t.Fatal(err)
			}
			if popup.Open || len(ui.overlays) != 0 || ui.Focused() != "" {
				t.Fatal("unavailable anchor retained popup or unavailable focus")
			}
			if err := ui.OpenOverlay(popup.ID); err == nil {
				t.Fatal("opened a popup with an unavailable anchor")
			}
		})
	}
}

func TestPopoverValidationAndManualCompatibility(t *testing.T) {
	nan := math.NaN()
	for _, options := range []PopoverOptions{
		{AnchorID: "missing"}, {AnchorID: "popup"}, {AnchorID: "anchor", Side: "diagonal"},
		{AnchorID: "anchor", Align: "middle"}, {AnchorID: "anchor", SideOffset: &nan},
		{AnchorID: "anchor", AlignOffset: nan}, {AnchorID: "anchor", CollisionPadding: -1},
	} {
		ui := NewUI()
		anchor := idButton("anchor", "Open")
		popup := idNewPopover("popup", PopoverProps{Options: options})
		if err := ui.AddTree(anchor, popup); err == nil {
			t.Fatalf("accepted invalid options: %+v", options)
		}
		if len(ui.widgets) != 0 || anchor.Widget.Parent != "" || popup.Widget.Parent != "" {
			t.Fatal("failed validation mutated the retained tree")
		}
	}
	ui := NewUI()
	if err := ui.AddTree(idFlexRow("parent").WithBounds(Rect{40, 50, 400, 300}).WithChildren(
		idPopover("manual").WithBounds(Rect{10, 20, 100, 80}))); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenOverlay("manual"); err != nil {
		t.Fatal(err)
	}
	if got, _ := ui.Bounds("manual"); got != (Rect{50, 70, 100, 80}) {
		t.Fatalf("manual parent-relative placement changed: %+v", got)
	}
}

func TestPopoverFlexSizingAndMeasuredContent(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{X: 20, Y: 30, W: 400, H: 300}
	ui.MeasureWidget = func(w *Widget) (float64, float64) { return 100, 36 }
	popup := idPopover("popup", idFlexColumn("content",
		idInput("first"), idInput("second")).Gap(8).Fluid()).Anchor("anchor").PopoverAlign(PopoverStart).WithFlex(FlexStyle{Width: Percent(50), MaxWidth: Px(250)})
	if err := ui.AddTree(idButton("anchor", "Open").WithBounds(Rect{50, 60, 80, 30}), popup); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenOverlay("popup"); err != nil {
		t.Fatal(err)
	}
	if got, _ := ui.Bounds("popup"); got != (Rect{50, 94, 200, 97}) {
		t.Fatalf("automatic content bounds=%+v", got)
	}
	if first, _ := ui.Bounds("first"); first.W != 200 || first.H != 36 {
		t.Fatalf("child did not use available width and measured height: %+v", first)
	}
	if err := ui.Layout(Rect{X: 20, Y: 30, W: 700, H: 500}); err != nil {
		t.Fatal(err)
	}
	if got, _ := ui.Bounds("popup"); got.W != 250 {
		t.Fatalf("viewport-relative width did not respect maximum: %+v", got)
	}
}

func TestPopoverOpeningCallbackCanDisableAnchor(t *testing.T) {
	ui := NewUI()
	anchor := idButton("anchor", "Open").WithBounds(Rect{50, 60, 80, 30})
	popup := idPopover("popup").Anchor("anchor").OnOpenChange(func(open bool) {
		if open {
			anchor.Widget.Disabled = true
		}
	})
	if err := ui.AddTree(anchor, popup); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenOverlay("popup"); err != nil {
		t.Fatal(err)
	}
	if popup.Widget.Open || len(ui.overlays) != 0 || ui.Focused() != "" {
		t.Fatal("open callback left an unavailable popup focused")
	}
}

func TestPopoverContentScrollSurvivesRepositioning(t *testing.T) {
	ui := NewUI()
	if err := ui.AddTree(idButton("anchor", "Open").WithBounds(Rect{100, 60, 80, 30}),
		idPopover("popup", idScrollArea("content", idButton("item", "Visible after scrolling").WithBounds(Rect{10, 130, 150, 30})).ContentSize(0, 400).WithBounds(Rect{10, 10, 180, 80})).Anchor("anchor").WithBounds(Rect{W: 200, H: 100})); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenOverlay("popup"); err != nil {
		t.Fatal(err)
	}
	if err := ui.ScrollTo("content", 0, 100); err != nil {
		t.Fatal(err)
	}
	for _, viewport := range []Rect{{W: 220, H: 180}, {W: 400, H: 300}} {
		if err := ui.Layout(viewport); err != nil {
			t.Fatal(err)
		}
		if ui.byID["content"].ScrollY != 100 {
			t.Fatal("popup reanchoring reset its content scroll offset")
		}
		popup, _ := ui.Bounds("popup")
		item, _ := ui.Bounds("item")
		if item.X != popup.X+20 || item.Y != popup.Y+40 {
			t.Fatalf("scrolled content coordinates: popup=%+v item=%+v", popup, item)
		}
	}
}

func TestPopoverFollowsResizablePanelBeforeNextFrame(t *testing.T) {
	ui, split := resizableFixture(t, nil, 2)
	popup := &Widget{ID: "popup", Kind: PopoverKind, Bounds: Rect{W: 200, H: 100}, Popover: &PopoverOptions{AnchorID: "b-input", Align: PopoverStart}}
	addWidget(t, ui, popup)
	if err := ui.OpenOverlay(popup.ID); err != nil {
		t.Fatal(err)
	}
	before, _ := ui.Bounds(popup.ID)
	if err := ui.SetResizableLayout(split.ID, map[string]float64{"a": 70, "b": 30}); err != nil {
		t.Fatal(err)
	}
	anchor, _ := ui.Bounds("b-input")
	after, _ := ui.Bounds(popup.ID)
	if after.X <= before.X || after.X != anchor.X || after.Y != anchor.Y+anchor.H+4 || !popup.Open {
		t.Fatalf("panel resize left a stale popup: before=%+v after=%+v anchor=%+v", before, after, anchor)
	}
}
