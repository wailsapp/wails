package main

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestKitchenSinkMountsEverySection(t *testing.T) {
	app, err := newApp()
	if err != nil {
		t.Fatal(err)
	}
	if err := app.ui.Layout(fluidui.Rect{W: windowWidth, H: windowHeight}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"easing-panel", "presets-panel", "spring-panel", "values-panel", "lab-timeline-panel", "lab-plugins-panel", "keyframes-panel", "timeline-panel",
		"variants-panel", "gestures-panel", "text-panel", "wipes-panel",
		"presence-panel", "inview-panel", "filters-panel", "flip-panel", "api-panel",
	} {
		if _, ok := app.ui.Lookup(id); !ok {
			t.Fatalf("missing section %q", id)
		}
	}
	for _, id := range append(append(append(append([]string{}, app.variants...), app.keyframes...), app.texts...), app.wipes...) {
		w, ok := app.ui.Lookup(id)
		if !ok || w.Motion == nil {
			t.Fatalf("motion demo %q missing", id)
		}
	}
	app.ui.AnimationTime = 0
	if !app.ui.StepEffects() {
		t.Fatal("motion did not start")
	}
	if app.builder == nil {
		t.Fatal("timeline builder lab was not mounted")
	}
	app.builder.timeline.Seek(.25)
	if bar, ok := app.ui.Lookup("lab-bar-a"); !ok || bar.Transform == nil {
		t.Fatal("Timeline did not apply to a native widget")
	}
	app.builder.runPath(1)
	app.builder.stepPath(1.2)
	app.builder.setDraw(.5)
	app.builder.setText(.5)
	app.builder.setScroll(200)
	if label, ok := app.ui.Lookup("lab-typewriter"); !ok || label.Text == "" {
		t.Fatal("timeline text reveal did not reveal text")
	}
	app.playCSS("bounce")
	if preview := app.presetPreview(); preview == nil || preview.Motion == nil {
		t.Fatal("Animate.css preview did not receive a spec")
	}
	if len(fluidui.AnimationPresetNames()) != 97 {
		t.Fatalf("Animate.css names = %d", len(fluidui.AnimationPresetNames()))
	}
	app.ui.AnimationTime = .3
	app.ui.StepEffects()
	if err := app.ui.ReplayMotion("text-chars"); err != nil {
		t.Fatal(err)
	}
	if err := app.ui.SetMotionVariant("variant-1", "hidden"); err != nil {
		t.Fatal(err)
	}
	if app.presence == nil || len(app.presence.ids) != 3 {
		t.Fatalf("presence rows = %v", app.presence)
	}
	app.presence.add()
	if len(app.presence.ids) != 4 {
		t.Fatalf("presence add = %v", app.presence.ids)
	}
	app.presence.removeLast()
	if len(app.presence.ids) != 3 {
		t.Fatalf("presence remove = %v", app.presence.ids)
	}
}

func TestKitchenSinkLabs(t *testing.T) {
	app, err := newApp()
	if err != nil {
		t.Fatal(err)
	}
	if err := app.ui.Layout(fluidui.Rect{W: windowWidth, H: windowHeight}); err != nil {
		t.Fatal(err)
	}
	// Timeline transport applies to real widgets.
	app.timeline.seek(.3)
	if bar, ok := app.ui.Lookup("timeline-bar-a"); !ok || bar.Transform == nil {
		t.Fatalf("timeline bar did not receive a transform: %+v", bar)
	}
	app.timeline.play()
	if !app.timeline.step(.4) {
		t.Fatal("playing timeline did not advance")
	}
	app.timeline.pause()
	if app.timeline.step(.5) {
		t.Fatal("paused timeline kept repainting")
	}
	app.timeline.reverse()
	if !app.timeline.step(.6) {
		t.Fatal("reversed timeline did not advance")
	}

	// Spring laboratory.
	app.spring.reset()
	app.spring.trigger(.1)
	if !app.spring.step(.15) {
		t.Fatal("spring did not advance")
	}
	if value := app.spring.value; value <= 0 || value >= 100 {
		t.Fatalf("spring value = %v", value)
	}
	if status, ok := app.ui.Lookup("spring-status"); !ok || status.Text == "" {
		t.Fatal("spring status was not updated")
	}

	// Motion values and derivation.
	app.values.set(70)
	if app.values.derived.Get() != 30 || app.values.source.Get() != 70 {
		t.Fatalf("derived values = %v / %v", app.values.derived.Get(), app.values.source.Get())
	}
	if !app.values.step(.2) {
		t.Fatal("SpringValue did not advance")
	}

	// FLIP begins a view for every tile.
	app.flip.swap(.3)
	if !app.flip.step(.4) {
		t.Fatal("FLIP did not advance")
	}
	for i, view := range app.flip.views {
		if view == nil {
			t.Fatalf("tile %d has no FlipView", i)
		}
	}

	// Presence uses AddChildTree and RemoveAnimated on a live list.
	if _, ok := app.ui.Lookup("presence-row-0"); !ok {
		t.Fatal("initial presence rows were not mounted")
	}
	app.presence.add()
	if _, ok := app.ui.Lookup("presence-row-3"); !ok {
		t.Fatal("presence add did not mount a child tree")
	}
	app.ui.AnimationTime = 1
	app.ui.StepEffects()
	app.presence.removeLast()
	if _, ok := app.ui.Lookup("presence-row-3"); !ok {
		t.Fatal("animated removal detached the row immediately")
	}
	app.ui.AnimationTime = 3
	app.ui.StepEffects()
	if _, ok := app.ui.Lookup("presence-row-3"); ok {
		t.Fatal("settled exit did not detach the row")
	}

	// Scroll/in-view mapping responds without a browser observer.
	if !app.inviewScrolled(fluidui.ScrollOffset{Y: 80}) {
		t.Fatal("in-view state did not change")
	}
	if status, ok := app.ui.Lookup("inview-status"); !ok || status.Text == "" {
		t.Fatal("in-view status was not updated")
	}
}
