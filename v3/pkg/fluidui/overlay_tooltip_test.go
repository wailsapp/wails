package fluidui

import "testing"

func TestFocusReturnedByAnOverlayShowsNoTooltip(t *testing.T) {
	app := NewUI()
	addWidget(t, app, &Widget{ID: "trigger", Kind: ButtonKind, Text: "Open", Tooltip: "Opens it", Bounds: Rect{X: 10, Y: 10, W: 80, H: 30}})
	addWidget(t, app, &Widget{ID: "pop", Kind: PopoverKind, Bounds: Rect{X: 10, Y: 50, W: 200, H: 100}})
	addWidget(t, app, &Widget{ID: "field", Parent: "pop", Kind: InputKind, Bounds: Rect{X: 20, Y: 60, W: 180, H: 32}})
	if err := app.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	app.setFocus(app.byID["trigger"], true)
	if err := app.OpenOverlay("pop"); err != nil {
		t.Fatal(err)
	}
	app.setFocus(app.byID["field"], true)
	if err := app.CloseOverlay("pop"); err != nil {
		t.Fatal(err)
	}
	if app.focused != "trigger" || !app.focusVisible {
		t.Fatalf("focus %q visible %v, want the trigger with its ring", app.focused, app.focusVisible)
	}
	app.StepTooltips()
	if app.tooltipOwner() != nil || app.tooltip.pending != "" {
		t.Fatal("focus coming back opened the tooltip")
	}

	// Nor does moving the mouse elsewhere, or rebuilding the control, undo that.
	app.PointerMove(300, 200)
	if err := app.Replace("trigger", &Widget{ID: "trigger", Kind: ButtonKind, Text: "Open", Tooltip: "Opens it", Bounds: Rect{X: 10, Y: 10, W: 80, H: 30}}); err != nil {
		t.Fatal(err)
	}
	if !app.RestoreFocus("trigger") {
		t.Fatal("focus did not come back to the rebuilt control")
	}
	app.StepTooltips()
	if app.tooltipOwner() != nil {
		t.Fatal("rebuilding the focused control reopened its dismissed tooltip")
	}

	app.setFocus(app.byID["field"], true)
	app.setFocus(app.byID["trigger"], true)
	app.StepTooltips()
	if app.tooltipOwner() == nil {
		t.Fatal("arriving at the control by keyboard no longer shows its tooltip")
	}
}
