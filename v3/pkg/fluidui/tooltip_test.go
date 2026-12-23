package fluidui

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestTooltipPlacementMatchesBrowserFixtures(t *testing.T) {
	data, err := os.ReadFile("testdata/tooltip-placement.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name         string
		Anchor, Want Rect
		Options      TooltipOptions
		Direction    Direction
		Side         TooltipSide
		Arrow        bool
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			ui := NewUI()
			anchor := idButton("anchor", "Help").WithBounds(tc.Anchor).WithTooltip("Help").WithTooltipOptions(tc.Options)
			if err := ui.AddTree(idNewDirection("dir", tc.Direction, anchor)); err != nil {
				t.Fatal(err)
			}
			ui.Viewport = Rect{W: 320, H: 300}
			bounds, side := ui.tooltipPlacement(ui.byID["anchor"], Rect{W: 100, H: 28})
			if bounds != tc.Want || side != tc.Side {
				t.Fatalf("placement=%+v/%s want=%+v/%s", bounds, side, tc.Want, tc.Side)
			}
			x, y, visible := tooltipArrowCenter(bounds, tc.Anchor, side)
			if visible != tc.Arrow {
				t.Fatalf("arrow visibility=%v", visible)
			}
			if visible && (side == TooltipTop || side == TooltipBottom) && x != tc.Anchor.X+tc.Anchor.W/2 {
				t.Fatal("shifted tooltip's arrow did not follow the trigger horizontally")
			}
			if visible && (side == TooltipLeft || side == TooltipRight) && y != tc.Anchor.Y+tc.Anchor.H/2 {
				t.Fatal("shifted tooltip's arrow did not follow the trigger vertically")
			}
		})
	}
}

func TestTooltipResizeManualBoundsAndValidation(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "help", Kind: ButtonKind, Bounds: Rect{220, 50, 80, 30}, Tooltip: "Help"}
	addWidget(t, ui, w)
	for _, tc := range []struct{ width, x float64 }{{400, 210}, {280, 180}, {400, 210}} {
		if err := ui.Layout(Rect{W: tc.width, H: 300}); err != nil {
			t.Fatal(err)
		}
		bounds, _ := ui.tooltipPlacement(w, Rect{W: 100, H: 28})
		if bounds.X != tc.x {
			t.Fatalf("width=%v bounds=%+v", tc.width, bounds)
		}
	}
	w.TooltipBounds = Rect{9, 11, 120, 40}
	if bounds, _ := ui.tooltipPlacement(w, Rect{W: 100, H: 28}); bounds != w.TooltipBounds {
		t.Fatal("manual bounds were repositioned")
	}
	for _, options := range []TooltipOptions{{Side: "invalid"}, {Align: "invalid"}, {SideOffset: math.Inf(1)}, {AlignOffset: math.NaN()}, {CollisionPadding: -1}} {
		err := ui.AddTree(idButton("bad", "Bad").WithTooltip("Help").WithTooltipOptions(options))
		if err == nil || ui.byID["bad"] != nil {
			t.Fatal("invalid tooltip was registered")
		}
	}
}

func TestTooltipAncestorScrollDismissalAndFocusReveal(t *testing.T) {
	r, _ := gpuRoutingRenderer(t, 400, 400, 1, NeutralLight())
	ui := NewUI()
	ui.Viewport = Rect{W: 400, H: 400}
	addWidget(t, ui, &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{20, 20, 200, 100}, ContentHeight: 600})
	addWidget(t, ui, &Widget{ID: "other", Kind: ScrollAreaKind, Bounds: Rect{230, 20, 150, 100}, ContentHeight: 600})
	addWidget(t, ui, &Widget{ID: "help", Parent: "scroll", Kind: ButtonKind, Bounds: Rect{20, 250, 100, 30}, Tooltip: "Help"})
	if err := ui.Focus("help"); err != nil {
		t.Fatal(err)
	}
	if ui.byID["scroll"].ScrollY == 0 || ui.tooltipOwner() == nil {
		t.Fatal("focus reveal suppressed the new tooltip")
	}
	ui.drawTooltip(r)
	for _, scroll := range []struct {
		id string
		y  float64
	}{{"other", 40}, {"scroll", ui.byID["scroll"].ScrollY}} {
		if err := ui.ScrollTo(scroll.id, 0, scroll.y); err != nil {
			t.Fatal(err)
		}
		if ui.tooltipOwner() == nil {
			t.Fatal("unrelated/no-op scroll dismissed tooltip")
		}
	}
	if err := ui.ScrollTo("scroll", 0, 220); err != nil {
		t.Fatal(err)
	}
	if ui.tooltipOwner() != nil {
		t.Fatal("ancestor scroll retained a displayed tooltip")
	}
	_ = ui.Focus("other")
	_ = ui.Focus("help")
	if ui.tooltipOwner() == nil {
		t.Fatal("new keyboard focus did not restore tooltip")
	}
}

func TestTooltipGPUDispatchAndDismissal(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		r, g := gpuRoutingRenderer(t, 320, 300, 1, theme)
		ui := NewUI()
		ui.Viewport = Rect{W: 320, H: 300}
		if err := ui.AddTree(idButton("help", "Help").WithBounds(Rect{120, 5, 80, 30}).WithTooltip("Help")); err != nil {
			t.Fatal(err)
		}
		_ = ui.Focus("help")
		ui.drawTooltip(r)
		if g.fills != 1 || g.texts != 1 || g.polygons != 1 {
			t.Fatalf("tooltip did not use GPU primitives: fills=%d texts=%d arrows=%d", g.fills, g.texts, g.polygons)
		}
		assertOnlyGPUStorage(t, r)
		ui.KeyDown(KeyEscape, false)
		ui.drawTooltip(r)
		if g.fills != 1 || ui.shownTooltip != "" {
			t.Fatal("dismissed tooltip still painted")
		}
	}
}

func TestTooltipActivationDismissesWithoutEatingClicks(t *testing.T) {
	for _, pointer := range []bool{false, true} {
		ui := NewUI()
		clicks := 0
		button := idButton("help", "Help").OnClick(func() { clicks++ }).WithBounds(Rect{20, 20, 100, 30}).WithTooltip("Help")
		if err := ui.AddTree(button); err != nil {
			t.Fatal(err)
		}
		if pointer {
			ui.PointerMove(30, 30)
			ui.PointerDown(30, 30)
			if ui.tooltipOwner() != nil {
				t.Fatal("pointer down left the tooltip visible")
			}
			ui.PointerUp(30, 30)
		} else {
			_ = ui.Focus("help")
			ui.KeyDown(KeyEnter, false)
		}
		if ui.tooltipOwner() != nil || clicks != 1 {
			t.Fatalf("activation failed: clicks=%d tooltip=%v", clicks, ui.tooltipOwner())
		}
		ui.PointerMove(200, 200)
		ui.PointerMove(30, 30)
		if ui.tooltipOwner() == nil {
			t.Fatal("new hover failed to restore dismissed tooltip")
		}
	}
}
