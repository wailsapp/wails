package gallery

import (
	"fmt"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestControlMorphResizePreservesEditedStatesAndTheme(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			d, err := New(dark)
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()
			app := d.UI
			app.ReducedMotion = true
			if err := app.Layout(fluidui.Rect{W: 1000, H: 850}); err != nil {
				t.Fatal(err)
			}
			app.Update(0)
			row := studyWidget(t, d, "dynamic-control-morph-layer-0")
			stage := studyWidget(t, d, "dynamic-control-morph-stage")
			a, err := app.CaptureComponentMorph(stage.ID)
			if err != nil {
				t.Fatal(err)
			}
			b := a.Clone()
			for i := range b.Parts {
				if b.Parts[i].ID == row.ID {
					b.Parts[i].Surface.Radius = 21
				}
			}
			if err := app.MorphComponent(stage.ID, b, fluidui.Transition{}); err != nil {
				t.Fatal(err)
			}
			for _, width := range []float64{680, 1200, 760} {
				if err := app.Layout(fluidui.Rect{W: width, H: 850}); err != nil {
					t.Fatal(err)
				}
				if stage.OnStep(app, stage) {
					t.Fatal("percentage-width rows unnecessarily changed their morph target on resize")
				}
				if row.Surface.Radius != 21 || row.Bounds.W != stage.Bounds.W {
					t.Fatal("resize lost the edited state or stopped following the container", row.Bounds, stage.Bounds)
				}
			}
			if err := app.MorphComponent(stage.ID, a, fluidui.Transition{}); err != nil || row.Surface.Radius != 10 {
				t.Fatal("saved A no longer restores the original properties", err)
			}
			d.SetThemeState(!dark)
			if !stage.OnStep(app, stage) || row.Surface.Fill.Color != Theme(!dark).Card {
				t.Fatal("resize fast path swallowed the theme change")
			}
			studyActivate(t, d, "dynamic-control-morph-all")
			if err := app.Layout(fluidui.Rect{W: 680, H: 850}); err != nil {
				t.Fatal(err)
			}
			if !stage.OnStep(app, stage) || row.Bounds.H != 36 || row.Bounds.W >= stage.Bounds.W {
				t.Fatal("grouped resize did not update chip geometry", row.Bounds, stage.Bounds)
			}
		})
	}
}

func TestControlMorphContainerResizeDuringSplitKeepsTransition(t *testing.T) {
	d := morphFixture(t)
	app := d.UI
	studyActivate(t, d, "dynamic-control-morph-pair")
	app.Update(time.Second)
	studyActivate(t, d, "dynamic-control-morph-clear")
	app.Update(1100 * time.Millisecond)
	row := studyWidget(t, d, "dynamic-control-morph-layer-0")
	before, _ := app.Bounds(row.ID)
	if before.H <= 36 || before.H >= 88 {
		t.Fatal("fixture has no active split", before)
	}
	// Container resizing preserves animation. Top-level viewport resizing has
	// an independent engine policy that immediately settles layout effects.
	stage := studyWidget(t, d, "dynamic-control-morph-stage")
	stage.Flex.Width = fluidui.Px(300)
	if err := app.Layout(app.Viewport); err != nil {
		t.Fatal(err)
	}
	app.Update(1100 * time.Millisecond)
	after, _ := app.Bounds(row.ID)
	if after.H != before.H {
		t.Fatal("resize restarted or snapped the ongoing split", before, after)
	}
	app.Update(1500 * time.Millisecond)
	settled, _ := app.Bounds(row.ID)
	if settled.H != 88 || studyWidget(t, d, "dynamic-control-morph-layer-0-opacity").Value != 42 {
		t.Fatal("split failed to settle with retained values", settled)
	}
}

func morphFixture(t *testing.T) *Demo {
	t.Helper()
	d, err := New(false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	if err := d.UI.Layout(fluidui.Rect{W: 1000, H: 850}); err != nil {
		t.Fatal(err)
	}
	d.UI.Update(0)
	return d
}

func TestControlMorphNonadjacentMembers(t *testing.T) {
	d := morphFixture(t)
	d.UI.ReducedMotion = true
	studyActivate(t, d, "dynamic-control-morph-layer-0-select")
	studyActivate(t, d, "dynamic-control-morph-layer-2-select")
	d.UI.Update(time.Second)
	if err := d.UI.Focus("dynamic-control-morph-shared-opacity"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyHome, false)
	for i, want := range []float64{0, 68, 0} {
		id := []string{"dynamic-control-morph-layer-0-opacity", "dynamic-control-morph-layer-1-opacity", "dynamic-control-morph-layer-2-opacity"}[i]
		if got := studyWidget(t, d, id).Value; got != want {
			t.Fatalf("%s = %g, want %g", id, got, want)
		}
	}
	first, _ := d.UI.Bounds("dynamic-control-morph-layer-0")
	third, _ := d.UI.Bounds("dynamic-control-morph-layer-2")
	middle, _ := d.UI.Bounds("dynamic-control-morph-layer-1")
	if first.Y != third.Y || middle.Y <= third.Y || middle.H != 88 {
		t.Fatalf("nonadjacent members did not combine: %v %v %v", first, middle, third)
	}
}

func TestControlsCombineIntoSharedEditorAndRestoreValues(t *testing.T) {
	d := morphFixture(t)
	app := d.UI
	first := studyWidget(t, d, "dynamic-control-morph-layer-0-opacity")
	third := studyWidget(t, d, "dynamic-control-morph-layer-2-opacity")
	check := studyWidget(t, d, "dynamic-control-morph-layer-0-select")
	studyActivate(t, d, "dynamic-control-morph-pair")
	if studyWidget(t, d, "dynamic-control-morph-group").Inert || !studyWidget(t, d, "dynamic-control-morph-layer-0-editors").Inert || studyWidget(t, d, "dynamic-control-morph-layer-2-editors").Inert {
		t.Fatal("group did not take over only its members")
	}
	if first.Value != 42 || third.Value != 84 {
		t.Fatal("selection itself changed values")
	}
	if err := app.Focus(first.ID); err == nil {
		t.Fatal("hidden individual editor remains focusable")
	}
	app.Update(400 * time.Millisecond)
	row, _ := app.Bounds("dynamic-control-morph-layer-0")
	other, _ := app.Bounds("dynamic-control-morph-layer-2")
	if row.H != 36 || other.H != 88 || row.W >= other.W {
		t.Fatalf("rows did not become chips: %v %v", row, other)
	}
	if studyWidget(t, d, check.ID) != check {
		t.Fatal("membership checkbox was replaced")
	}
	if err := app.Focus("dynamic-control-morph-shared-opacity"); err != nil {
		t.Fatal(err)
	}
	app.KeyDown(fluidui.KeyEnd, false)
	if first.Value != 100 || studyWidget(t, d, "dynamic-control-morph-layer-1-opacity").Value != 100 || third.Value != 84 {
		t.Fatal("shared editor did not change exactly the selected layers")
	}
	studyActivate(t, d, "dynamic-control-morph-shared-lock")
	if !first.Disabled || third.Disabled || !studyWidget(t, d, "dynamic-control-morph-shared-opacity").Disabled {
		t.Fatal("group lock was not applied to its members")
	}
	studyActivate(t, d, "dynamic-control-morph-release")
	app.Update(time.Second)
	if !studyWidget(t, d, "dynamic-control-morph-group").Inert || studyWidget(t, d, "dynamic-control-morph-layer-0-editors").Inert {
		t.Fatal("split did not restore individual controls")
	}
	if first != studyWidget(t, d, first.ID) || first.Value != 100 || !first.Disabled {
		t.Fatal("split discarded retained value or lock")
	}
	studyActivate(t, d, "dynamic-control-morph-layer-0-lock")
	if first.Disabled {
		t.Fatal("restored individual lock is not functional")
	}
}

func TestControlMorphReversalFocusResizeAndGate(t *testing.T) {
	d := morphFixture(t)
	app := d.UI
	// The PDF viewer reads and draws its document in the background. Let it
	// finish first, so the page it lays out does not move the morphs midway.
	pdf, ok := app.Lookup("catalogue-pdf")
	if !ok {
		t.Fatal("the gallery has no PDF viewer")
	}
	for deadline := time.Now().Add(10 * time.Second); pdf.OnStepPending != nil && pdf.OnStepPending(); {
		if time.Now().After(deadline) {
			t.Fatal("the PDF viewer did not finish its document")
		}
		app.Update(16 * time.Millisecond)
		if err := app.Layout(app.Viewport); err != nil {
			t.Fatal(err)
		}
		time.Sleep(5 * time.Millisecond)
	}
	studyActivate(t, d, "dynamic-control-morph-pair")
	app.Update(100 * time.Millisecond)
	before, _ := app.Bounds("dynamic-control-morph-layer-0")
	studyActivate(t, d, "dynamic-control-morph-clear")
	after, _ := app.Bounds("dynamic-control-morph-layer-0")
	if before != after {
		t.Fatal("reversal jumped")
	}
	app.Update(time.Second)
	studyActivate(t, d, "dynamic-control-morph-all")
	app.ReducedMotion = true
	app.Update(1100 * time.Millisecond)
	if app.HasPendingTimers() {
		t.Fatal("animations-off left pending motion")
	}
	if err := app.Focus("dynamic-control-morph-shared-opacity"); err != nil {
		t.Fatal(err)
	}
	// State can change while focus is inside the presentation that disappears.
	check := studyWidget(t, d, "dynamic-control-morph-layer-0-select")
	check.Checked = false
	check.OnEvent(fluidui.Event{Type: fluidui.Change, Value: false})
	check = studyWidget(t, d, "dynamic-control-morph-layer-1-select")
	check.Checked = false
	check.OnEvent(fluidui.Event{Type: fluidui.Change, Value: false})
	if app.Focused() == "dynamic-control-morph-shared-opacity" {
		t.Fatal("focus left in an inert presentation")
	}
	studyActivate(t, d, "dynamic-control-morph-all")
	if err := app.Layout(fluidui.Rect{W: 680, H: 700}); err != nil {
		t.Fatal(err)
	}
	app.Update(1200 * time.Millisecond)
	a, _ := app.Bounds("dynamic-control-morph-layer-0")
	c, _ := app.Bounds("dynamic-control-morph-layer-2")
	if a.X < 0 || c.X+c.W > 680 || a.H != 36 || c.H != 36 {
		t.Fatalf("narrow group invalid: %v %v", a, c)
	}
}
