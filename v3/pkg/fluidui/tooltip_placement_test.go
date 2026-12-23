package fluidui

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestTooltipPlacementTopEdgeRemainsInsideViewport(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 320, H: 300}
	trigger := &Widget{ID: "help", Kind: ButtonKind, Bounds: Rect{120, 5, 80, 30}, Tooltip: "Help"}
	addWidget(t, ui, trigger)
	if !ui.FocusWidget(trigger.ID) {
		t.Fatal("could not focus tooltip trigger")
	}
	r, _ := gpuRoutingRenderer(t, 320, 300, 1, NeutralLight())
	ui.drawTooltip(r)
	bounds := ui.tooltipBounds(trigger)
	if bounds.Y < 0 || bounds.Y < trigger.Bounds.Y+trigger.Bounds.H {
		t.Fatalf("top-edge tooltip must flip below its trigger inside the viewport: %+v", bounds)
	}
}

func TestTooltipPlacementMatchesSharedFixtures(t *testing.T) {
	data, err := os.ReadFile("testdata/tooltip-placement.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Direction string
		Anchor, Want    Rect
		Options         TooltipOptions
		Side            TooltipSide
		Arrow           bool
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			if tc.Direction == "rtl" {
				t.Skip("tooltip placement does not yet consume inherited widget direction")
			}
			ui := NewUI()
			ui.Viewport = Rect{W: 320, H: 300}
			trigger := &Widget{ID: "help", Kind: ButtonKind, Bounds: tc.Anchor, Tooltip: "Help", TooltipOptions: &tc.Options}
			addWidget(t, ui, trigger)
			bounds, side := ui.tooltipPlacement(trigger, Rect{W: 100, H: 28})
			if bounds != tc.Want || side != tc.Side {
				t.Fatalf("placement=%+v/%s, want=%+v/%s", bounds, side, tc.Want, tc.Side)
			}
			x, y, visible := tooltipArrowCenter(bounds, tc.Anchor, side)
			if visible != tc.Arrow {
				t.Fatalf("arrow visibility=%v, want=%v", visible, tc.Arrow)
			}
			if visible {
				assertTooltipArrowCenter(t, bounds, tc.Anchor, side, x, y)
			}
		})
	}
}

func assertTooltipArrowCenter(t *testing.T, bounds, anchor Rect, side TooltipSide, x, y float64) {
	t.Helper()
	anchorX, anchorY := anchor.X+anchor.W/2, anchor.Y+anchor.H/2
	want := map[TooltipSide][2]float64{
		TooltipTop:    {anchorX, bounds.Y + bounds.H - 2},
		TooltipBottom: {anchorX, bounds.Y + 2},
		TooltipLeft:   {bounds.X + bounds.W - 2, anchorY},
		TooltipRight:  {bounds.X + 2, anchorY},
	}[side]
	if [2]float64{x, y} != want {
		t.Fatalf("arrow center=(%g,%g), want=%v for %s", x, y, want, side)
	}
}

func TestTooltipPlacementResizeAndManualBounds(t *testing.T) {
	ui := NewUI()
	trigger := &Widget{ID: "help", Kind: ButtonKind, Bounds: Rect{220, 50, 80, 30}, Tooltip: "Help"}
	addWidget(t, ui, trigger)
	for _, tc := range []struct{ width, x float64 }{{400, 210}, {280, 180}, {400, 210}} {
		if err := ui.Layout(Rect{W: tc.width, H: 300}); err != nil {
			t.Fatal(err)
		}
		bounds, side := ui.tooltipPlacement(trigger, Rect{W: 100, H: 28})
		if bounds != (Rect{tc.x, 12, 100, 28}) || side != TooltipTop {
			t.Fatalf("viewport width=%g: stale or incorrect placement %+v/%s", tc.width, bounds, side)
		}
	}
	trigger.TooltipBounds = Rect{-9, -11, 120, 40}
	trigger.TooltipOptions = &TooltipOptions{Side: TooltipRight, Align: TooltipEnd, CollisionPadding: 20}
	if bounds, _ := ui.tooltipPlacement(trigger, Rect{W: 100, H: 28}); bounds != trigger.TooltipBounds {
		t.Fatal("automatic placement repositioned manual TooltipBounds")
	}
}

func TestTooltipPlacementInvalidOptionsRejectTreeAtomically(t *testing.T) {
	for _, tc := range []struct {
		name    string
		options TooltipOptions
		bounds  Rect
	}{
		{name: "side", options: TooltipOptions{Side: "invalid"}},
		{name: "align", options: TooltipOptions{Align: "invalid"}},
		{name: "side offset", options: TooltipOptions{SideOffset: math.Inf(1)}},
		{name: "align offset", options: TooltipOptions{AlignOffset: math.NaN()}},
		{name: "negative padding", options: TooltipOptions{CollisionPadding: -1}},
		{name: "infinite padding", options: TooltipOptions{CollisionPadding: math.Inf(1)}},
		{name: "manual x", bounds: Rect{X: math.NaN(), W: 100, H: 28}},
		{name: "manual y", bounds: Rect{Y: math.Inf(1), W: 100, H: 28}},
		{name: "manual width", bounds: Rect{W: -1, H: 28}},
		{name: "manual height", bounds: Rect{W: 100, H: math.NaN()}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui := NewUI()
			valid := &Widget{ID: "valid", Kind: ButtonKind}
			invalid := &Widget{ID: "invalid", Kind: ButtonKind, Tooltip: "Help", TooltipOptions: &tc.options, TooltipBounds: tc.bounds}
			if err := ui.AddWidgets(valid, invalid); err == nil || len(ui.widgets) != 0 {
				t.Fatal("invalid tooltip placement was registered or partially mutated the tree")
			}
		})
	}
}

func TestTooltipPlacementFollowsTransformedAnchorWithoutScalingPopup(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 600, H: 400}
	parent := &Widget{ID: "parent", Kind: FlexKind, Bounds: Rect{40, 30, 200, 100}, Transform: &Transform{X: 80, Y: 40, ScaleX: 1.5, ScaleY: 2}}
	trigger := &Widget{ID: "help", Parent: parent.ID, Kind: ButtonKind, Bounds: Rect{10, 15, 80, 30}, Tooltip: "Help", TooltipOptions: &TooltipOptions{Side: TooltipBottom, Align: TooltipStart}}
	addWidget(t, ui, parent)
	addWidget(t, ui, trigger)
	bounds, side := ui.tooltipPlacement(trigger, Rect{W: 100, H: 28})
	if bounds != (Rect{135, 170, 100, 28}) || side != TooltipBottom {
		t.Fatalf("popup ignored the screen-space anchor or inherited its scale: %+v/%s", bounds, side)
	}
	x, y, visible := tooltipArrowCenter(bounds, ui.screenBounds(trigger), side)
	if !visible || x != 195 || y != 172 {
		t.Fatalf("arrow lost transformed anchor center: (%g,%g), visible=%v", x, y, visible)
	}
}

func tooltipPlacementRenderer(t *testing.T, theme Theme) (*Renderer, *themeGPU) {
	t.Helper()
	r, base := gpuRoutingRenderer(t, 400, 300, 1, theme)
	gpu := &themeGPU{recordingGPU: *base}
	r.gpu = gpu
	return r, gpu
}

func TestTooltipPlacementPaintsGPUPrimitivesAndHidesDetachedArrow(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		for _, tc := range []struct {
			anchor  Rect
			options TooltipOptions
			arrows  int
		}{
			{anchor: Rect{120, 5, 80, 30}, arrows: 1},
			{anchor: Rect{300, 130, 20, 30}, options: TooltipOptions{CollisionPadding: 8}},
		} {
			r, gpu := tooltipPlacementRenderer(t, theme)
			ui := NewUI()
			ui.Viewport = Rect{W: 320, H: 300}
			trigger := &Widget{ID: "help", Kind: ButtonKind, Bounds: tc.anchor, Tooltip: "A tooltip needs room", TooltipOptions: &tc.options}
			addWidget(t, ui, trigger)
			ui.FocusWidget(trigger.ID)
			ui.drawTooltip(r)
			if gpu.fills != 1 || gpu.texts != 1 || gpu.polygons != tc.arrows || gpu.bitmaps != 0 {
				t.Fatalf("dark=%v: tooltip dispatch fills=%d texts=%d arrows=%d bitmaps=%d", theme.Dark, gpu.fills, gpu.texts, gpu.polygons, gpu.bitmaps)
			}
			want := theme.Foreground
			if theme.Dark {
				want = theme.Popover
			}
			if gpu.painted[0].bounds != ui.tooltipBounds(trigger) || gpu.painted[0].ink != want {
				t.Fatal("tooltip paint diverged from placement bounds or theme")
			}
			assertOnlyGPUStorage(t, r)
		}
	}
}

func TestTooltipPlacementManualDrawingKeepsLegacyRenderer(t *testing.T) {
	ui := NewUI()
	trigger := &Widget{ID: "help", Kind: ButtonKind, Bounds: Rect{120, 130, 80, 30}, Tooltip: "Help", TooltipBounds: Rect{9, 11, 120, 40}, TooltipOptions: &TooltipOptions{Side: TooltipRight}}
	addWidget(t, ui, trigger)
	ui.FocusWidget(trigger.ID)
	r, actual := gpuRoutingRenderer(t, 320, 300, 1, NeutralLight())
	legacy, expected := gpuRoutingRenderer(t, 320, 300, 1, NeutralLight())
	ui.drawTooltip(r)
	legacy.Tooltip(trigger.TooltipBounds, trigger.Tooltip)
	if actual.geometryHash != expected.geometryHash || actual.fills != expected.fills || actual.texts != expected.texts || actual.polygons != expected.polygons {
		t.Fatal("manual tooltip drawing changed from Renderer.Tooltip")
	}
}

func TestTooltipPlacementResizeUpdatesPaintAndPointerBounds(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 280, H: 300}
	trigger := &Widget{ID: "help", Kind: ButtonKind, Bounds: Rect{220, 50, 80, 30}, Tooltip: "A tooltip needs room"}
	addWidget(t, ui, trigger)
	clicks := 0
	addWidget(t, ui, &Widget{ID: "covered", Kind: ButtonKind, Bounds: Rect{0, 0, 400, 40}, OnEvent: func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}})
	r, gpu := tooltipPlacementRenderer(t, NeutralLight())
	ui.FocusWidget(trigger.ID)
	ui.drawTooltip(r)
	before := gpu.painted[len(gpu.painted)-1].bounds
	ui.Viewport.W = 400
	ui.drawTooltip(r)
	after := gpu.painted[len(gpu.painted)-1].bounds
	if after.X <= before.X || after.X+after.W > 400 || ui.tooltipBounds(trigger) != after {
		t.Fatalf("resized paint/input bounds disagree: before=%+v after=%+v", before, after)
	}
	x, y := after.X+after.W/2, after.Y+after.H/2
	ui.PointerMove(x, y)
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if clicks != 0 || ui.tooltipOwner() != trigger {
		t.Fatal("click within the resized tooltip reached covered content")
	}
	ui.PointerDown(before.X+1, y)
	ui.PointerUp(before.X+1, y)
	if clicks != 1 {
		t.Fatal("stale pre-resize tooltip bounds swallowed a click outside the new popup")
	}
}

type tooltipArrowHitCase struct {
	name     string
	anchor   Rect
	options  TooltipOptions
	manual   Rect
	point    [2]float64
	consumes bool
}

func TestTooltipPlacementArrowOwnsOnlyVisiblePointerRegion(t *testing.T) {
	for _, tc := range []tooltipArrowHitCase{
		{name: "automatic right arrow", anchor: Rect{120, 130, 80, 30}, options: TooltipOptions{Side: TooltipRight}, point: [2]float64{207, 145}, consumes: true},
		{name: "manual legacy triangle", anchor: Rect{120, 130, 80, 30}, manual: Rect{210, 131, 100, 28}, point: [2]float64{260, 160}, consumes: true},
		{name: "hidden shifted arrow", anchor: Rect{300, 130, 20, 30}, options: TooltipOptions{CollisionPadding: 8}, point: [2]float64{310, 123}},
	} {
		for _, gesture := range []string{"primary", "secondary"} {
			t.Run(tc.name+"/"+gesture, func(t *testing.T) {
				checkTooltipArrowGesture(t, tc, gesture)
			})
		}
	}
}

func checkTooltipArrowGesture(t *testing.T, tc tooltipArrowHitCase, gesture string) {
	t.Helper()
	ui := NewUI()
	ui.Viewport = Rect{W: 320, H: 300}
	trigger := &Widget{ID: "help", Kind: ButtonKind, Bounds: tc.anchor, Tooltip: "Help", TooltipOptions: &tc.options, TooltipBounds: tc.manual}
	addWidget(t, ui, trigger)
	x, y := tc.point[0], tc.point[1]
	clicks, menus := 0, 0
	addWidget(t, ui, &Widget{ID: "covered-menu", Kind: ContextMenuKind, Bounds: Rect{x - 2, y - 2, 4, 4}, Options: []SelectOption{{Value: "one", Label: "One"}}, OnEvent: func(e Event) {
		if e.Type == OpenChange && e.Value == true {
			menus++
		}
	}})
	addWidget(t, ui, &Widget{ID: "covered-button", Parent: "covered-menu", Kind: ButtonKind, Bounds: Rect{W: 4, H: 4}, OnEvent: func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}})
	ui.FocusWidget(trigger.ID)
	ui.tooltip.size = Rect{W: 100, H: 28}
	if ui.tooltipBounds(trigger).Contains(x, y) || ui.tooltipOwner() != trigger {
		t.Fatal("arrow fixture must start outside the body of an open tooltip")
	}
	if tc.consumes {
		ui.PointerMove(x, y)
		if ui.tooltipOwner() != trigger || ui.hover == "covered-button" {
			t.Fatal("visible arrow failed to retain portal hover ownership")
		}
	}
	wantClicks, wantMenus := 0, 0
	if gesture == "secondary" {
		ui.SecondaryPointerDown(x, y)
		if !tc.consumes {
			wantMenus = 1
		}
	} else {
		ui.PointerDown(x, y)
		ui.PointerUp(x, y)
		if !tc.consumes {
			wantClicks = 1
		}
	}
	if clicks != wantClicks || menus != wantMenus {
		t.Fatalf("arrow input clicks=%d menus=%d, want clicks=%d menus=%d", clicks, menus, wantClicks, wantMenus)
	}
	if tc.consumes && (ui.tooltipOwner() != trigger || ui.focused != trigger.ID) {
		t.Fatal("visible-arrow gesture closed the tooltip or moved focus")
	}
}
