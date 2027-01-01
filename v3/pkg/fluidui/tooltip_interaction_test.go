package fluidui

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestTooltipPointerPathsMatchBrowser(t *testing.T) {
	data, err := os.ReadFile("testdata/tooltip-interaction.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name      string
		Anchor    Rect
		Options   TooltipOptions
		Direction Direction
		Steps     []struct {
			X, Y float64
			Open bool
		}
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			ui := NewUI()
			ui.Viewport = Rect{W: 320, H: 300}
			e := idButton("help", "Help").WithBounds(tc.Anchor).WithTooltip("Help").WithTooltipOptions(tc.Options)
			if err := ui.AddTree(idNewDirection("dir", tc.Direction, e)); err != nil {
				t.Fatal(err)
			}
			for i, step := range tc.Steps {
				ui.PointerMove(step.X, step.Y)
				// The browser fixture specifies a 100x28 content box. Position is
				// calculated by the production collision/placement implementation.
				ui.tooltip.size = Rect{W: 100, H: 28}
				if got := ui.tooltipOwner() != nil; got != step.Open {
					t.Fatalf("step %d (%g,%g): open=%v want=%v", i, step.X, step.Y, got, step.Open)
				}
			}
		})
	}
}

func tooltipTimingFixture(t *testing.T) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	ui.Viewport = Rect{W: 400, H: 400}
	ui.TooltipTiming.OpenDelay = 200 * time.Millisecond
	w := &Widget{ID: "first", Kind: ButtonKind, Bounds: Rect{120, 130, 80, 30}, Tooltip: "Help"}
	addWidget(t, ui, w)
	addWidget(t, ui, &Widget{ID: "second", Kind: ButtonKind, Bounds: Rect{230, 230, 80, 30}, Tooltip: "Second"})
	return ui, w
}

func TestTooltipDelaySkipExpiryAndFocus(t *testing.T) {
	ui, w := tooltipTimingFixture(t)
	ui.PointerMove(160, 145)
	if ui.Update(199*time.Millisecond) || ui.tooltipOwner() != nil {
		t.Fatal("tooltip opened before its delay")
	}
	if !ui.Update(200*time.Millisecond) || ui.tooltipOwner() != w {
		t.Fatal("elapsed delay did not invalidate the frame and open the tooltip")
	}
	ui.PointerMove(250, 240)
	if ui.tooltip.owner != "second" {
		t.Fatal("provider did not skip the second tooltip's delay")
	}
	ui.PointerMove(350, 300)
	ui.Update(501 * time.Millisecond)
	ui.PointerMove(160, 145)
	ui.Update(700 * time.Millisecond)
	if ui.tooltipOwner() != nil {
		t.Fatal("expired skip interval still bypassed the opening delay")
	}
	if !ui.Update(701*time.Millisecond) || ui.tooltipOwner() != w {
		t.Fatal("normal delay did not resume")
	}
	ui.KeyDown(KeyEscape, false)
	ui.PointerMove(160, 145)
	if ui.tooltipOwner() != nil {
		t.Fatal("stationary pointer reopened an escaped tooltip")
	}
	if err := ui.Focus(w.ID); err != nil {
		t.Fatal(err)
	}
	if ui.tooltipOwner() != w {
		t.Fatal("keyboard focus waited for the hover delay")
	}
}

func TestTooltipDelayCancellationOverrideAndSkipDisabled(t *testing.T) {
	ui, w := tooltipTimingFixture(t)
	ui.TooltipTiming.SkipDelay = 0
	ui.PointerMove(160, 145)
	ui.PointerMove(350, 300)
	if ui.Update(time.Second) || ui.tooltipOwner() != nil {
		t.Fatal("cancelled hover timer opened a tooltip")
	}
	zero := time.Duration(0)
	w.TooltipOptions = &TooltipOptions{OpenDelay: &zero}
	ui.PointerMove(160, 145)
	if ui.tooltipOwner() != w {
		t.Fatal("per-trigger zero delay did not override global timing")
	}
	ui.PointerMove(250, 240)
	ui.Update(1199 * time.Millisecond)
	if ui.tooltipOwner() != nil {
		t.Fatal("zero SkipDelay still skipped the delay")
	}
	if !ui.Update(1200 * time.Millisecond) {
		t.Fatal("second tooltip did not open on schedule")
	}
	negative := -time.Second
	err := ui.AddTree(idButton("bad-delay", "Bad").WithTooltip("Help").WithTooltipOptions(TooltipOptions{OpenDelay: &negative}))
	if err == nil || ui.byID["bad-delay"] != nil {
		t.Fatal("negative tooltip delay was registered")
	}
}

func TestTooltipContentBlocksClicksAndFollowsResize(t *testing.T) {
	r, _ := gpuRoutingRenderer(t, 400, 400, 1, NeutralDark())
	ui, w := tooltipTimingFixture(t)
	clicks := 0
	addWidget(t, ui, &Widget{ID: "covered", Kind: ButtonKind, Bounds: Rect{0, 60, 400, 60}, OnEvent: func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}})
	_ = ui.Focus(w.ID)
	ui.drawTooltip(r)
	bounds := ui.tooltipBounds(w)
	ui.PointerMove(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	ui.PointerDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	ui.PointerUp(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	if clicks != 0 || ui.tooltipOwner() != w || ui.Focused() != w.ID {
		t.Fatal("tooltip click reached a covered control, closed tooltip or stole focus")
	}
	w.Bounds.X += 50
	if actual := ui.tooltipBounds(w); actual.X != bounds.X+50 {
		t.Fatalf("tooltip retained old hit bounds after layout: %+v", actual)
	}
	w.Hidden = true
	if !ui.Update(time.Second) || ui.tooltipOwner() != nil {
		t.Fatal("hidden trigger retained tooltip or failed to invalidate frame")
	}
}

func TestTooltipDisableHoverAndRemovedPendingOwner(t *testing.T) {
	ui, w := tooltipTimingFixture(t)
	w.TooltipOptions = &TooltipOptions{DisableHoverableContent: true}
	ui.TooltipTiming.OpenDelay = 0
	ui.PointerMove(160, 145)
	ui.tooltip.size = Rect{W: 100, H: 28}
	ui.PointerMove(160, 125)
	if ui.tooltipOwner() != nil {
		t.Fatal("disabled hoverable content retained tooltip")
	}
	ui.TooltipTiming.OpenDelay = time.Second
	ui.TooltipTiming.SkipDelay = 0
	ui.PointerMove(160, 145)
	if err := ui.Remove(w.ID); err != nil {
		t.Fatal(err)
	}
	if ui.tooltip.pending != "" || ui.Update(2*time.Second) || ui.tooltipOwner() != nil {
		t.Fatal("removed owner retained an opening timer")
	}
}

func TestTooltipClickDoesNotReopenUntilPointerReentry(t *testing.T) {
	ui, _ := tooltipTimingFixture(t)
	ui.TooltipTiming.OpenDelay = 0
	ui.PointerMove(160, 145)
	ui.PointerDown(160, 145)
	ui.PointerUp(160, 145)
	ui.PointerMove(160, 145)
	if ui.tooltipOwner() != nil {
		t.Fatal("adapter's stationary pointer reopened the activated tooltip")
	}
	ui.PointerMove(350, 300)
	ui.PointerMove(160, 145)
	if ui.tooltipOwner() == nil {
		t.Fatal("new pointer entry failed to reopen tooltip")
	}
}

func TestTooltipPointerPressCancelsPending(t *testing.T) {
	ui, _ := tooltipTimingFixture(t)
	ui.PointerMove(160, 145)
	ui.PointerDown(160, 145)
	if ui.Update(time.Second) || ui.tooltipOwner() != nil || ui.tooltip.pending != "" {
		t.Fatal("press left a tooltip opening timer running")
	}
	ui.PointerUp(160, 145)
	ui.PointerMove(160, 145)
	if ui.Update(2*time.Second) || ui.tooltipOwner() != nil {
		t.Fatal("release restarted a dismissed tooltip's timer")
	}
}

func TestTooltipEscapeKeepsItsDialogOpen(t *testing.T) {
	ui := NewUI()
	if err := ui.AddTree(idDialog("dialog", idButton("help", "Help").WithTooltip("Help"))); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus("help"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEscape, false)
	if !ui.byID["dialog"].Open || ui.tooltipOwner() != nil {
		t.Fatal("Escape dismissed the tooltip's parent dialog")
	}
	ui.KeyDown(KeyEscape, false)
	if ui.byID["dialog"].Open {
		t.Fatal("second Escape did not dismiss dialog")
	}
}
