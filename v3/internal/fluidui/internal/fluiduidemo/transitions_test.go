package fluiduidemo

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"testing"
)

func TestTransitionStudyRetainsDraftAndReversesPanes(t *testing.T) {
	d, err := NewTransitions(true)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	app := d.UI
	if err := app.Layout(fluidui.Rect{W: 1440, H: 1000}); err != nil {
		t.Fatal(err)
	}
	note := studyWidget(t, d, "transition-note")
	original := note.Text
	if err := app.Focus(note.ID); err != nil {
		t.Fatal(err)
	}
	if err := app.SetSelection(note.ID, 0, 0); err != nil {
		t.Fatal(err)
	}
	app.TextInput("An unsaved thought. ")
	if err := app.SetSelection(note.ID, 3, 12); err != nil {
		t.Fatal(err)
	}
	d.transitions.togglePane(true)
	app.AnimationTime = .07
	app.StepEffects()
	a, _ := app.Bounds("transition-sidebar")
	b, _ := app.Bounds("transition-library")
	if a.W <= 0 || a.W >= 232 || math.Abs(a.X+a.W-b.X) > .01 {
		t.Fatalf("panes not joined in motion: %v %v", a, b)
	}
	d.transitions.togglePane(true)
	reversed, _ := app.Bounds("transition-sidebar")
	if a != reversed {
		t.Fatal("reversal jumped")
	}
	app.AnimationTime = .5
	app.StepEffects()
	anchor, caret, _ := app.Selection(note.ID)
	if app.Focused() != note.ID || anchor != 3 || caret != 12 || note.Text == original {
		t.Fatal("pane movement reset editing state")
	}
	if !app.Undo(note.ID) || note.Text != original {
		t.Fatal("pane movement lost undo history")
	}
	// Focus in a closing pane relocates, and closed controls cannot receive keys.
	if err := app.Focus("transition-search"); err != nil {
		t.Fatal(err)
	}
	d.transitions.togglePane(false)
	if app.Focused() != note.ID {
		t.Fatal("focus remained in closing pane")
	}
	if err := app.Focus("transition-search"); err == nil {
		t.Fatal("closing pane still focusable")
	}
	for _, node := range app.AccessibilityTree() {
		if node.WidgetID == "transition-search" {
			t.Fatal("closing pane remains accessible")
		}
	}
}

func TestTransitionStudyNavigationReorderAndGate(t *testing.T) {
	d, err := NewTransitions(false)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	app := d.UI
	if err := app.Layout(fluidui.Rect{W: 1440, H: 1000}); err != nil {
		t.Fatal(err)
	}
	studyActivate(t, d, "transition-nav-1")
	app.AnimationTime = .06
	app.StepEffects()
	a, _ := app.Bounds("transition-nav-0")
	b, _ := app.Bounds("transition-nav-1")
	if a.W <= 36 || a.W >= 112 || b.W <= 36 || b.W >= 112 || math.Abs(a.X+a.W+6-b.X) > .01 {
		t.Fatalf("navigation snapped or lost spacing: %v %v", a, b)
	}
	// Click the control where it is displayed, while the neighbours move.
	app.PointerDown(b.X+10, b.Y+10)
	app.PointerUp(b.X+10, b.Y+10)
	if !studyWidget(t, d, "transition-nav-1").Checked {
		t.Fatal("selected navigation toggled off")
	}
	studyActivate(t, d, "transition-reorder")
	app.AnimationTime = .1
	app.StepEffects()
	first, _ := app.Bounds("transition-project-0")
	app.ReducedMotion = true
	app.StepEffects()
	final, _ := app.Bounds("transition-project-0")
	if final.Y <= first.Y {
		t.Fatal("reorder did not move before settling")
	}
	for range 4 {
		app.AnimationTime++
		app.StepEffects()
	}
	if app.StepEffects() {
		t.Fatal("animations-off still requests frames")
	}
}

func TestTransitionStudyAdaptsPanesAndPreservesPreferences(t *testing.T) {
	d, err := NewTransitions(false)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, width := range []float64{1440, 800, 1440} {
		if err := d.UI.Layout(fluidui.Rect{W: width, H: 1000}); err != nil {
			t.Fatal(err)
		}
		d.UI.Update(0)
		s := d.transitions
		wantClosed := width == 800
		if s.sidebar.Inert != wantClosed || s.library.Inert != wantClosed {
			t.Fatalf("pane visibility at %g", width)
		}
		if !s.sidebarOpen || !s.libraryOpen {
			t.Fatal("resize lost open preferences")
		}
		bounds, _ := d.UI.Bounds("transition-document")
		if bounds.W < 400 {
			t.Fatalf("document too narrow: %v", bounds)
		}
	}
	d.UI.ReducedMotion = true
	d.UI.Update(0)
	if studyWidget(t, d, "motion-editor-animations").Checked {
		t.Fatal("editor did not follow system motion gate")
	}
	d.transitions.setTiming("navigation", fluidui.Transition{Duration: .7, Easing: fluidui.EaseLinear})
	if d.transitions.navigation.Widget.LayoutGroup.Duration != .7 || d.transitions.selected != 0 {
		t.Fatal("live editor changed selection or did not apply timing")
	}
}
