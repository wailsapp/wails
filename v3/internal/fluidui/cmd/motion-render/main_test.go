package main

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestPausedExportPreservesExactInitialState(t *testing.T) {
	for _, theme := range []fluidui.Theme{fluidui.NeutralDark(), fluidui.NeutralLight()} {
		demo, err := newExportDemo(theme, "wails", 2, true)
		if err != nil {
			t.Fatal(err)
		}
		for _, elapsed := range []float64{0, 1.0 / 30, 2, 30} {
			demo.Advance(elapsed)
		}
		if demo.Playing || demo.Field.Time != 2 || demo.Field.Shape != "wails" || demo.Field.Count != 12000 || demo.Theme.Dark != theme.Dark || demo.UI.AnimationTime != 0 {
			t.Fatalf("paused export state drifted: field=%+v playing=%v dark=%v", demo.Field, demo.Playing, demo.Theme.Dark)
		}
	}
}

func TestExportKeepsDefaultPlaybackBehavior(t *testing.T) {
	demo, err := newExportDemo(fluidui.NeutralDark(), "", 2, false)
	if err != nil {
		t.Fatal(err)
	}
	demo.Advance(0)
	demo.Advance(.5)
	if !demo.Playing || demo.Field.Time != 2.5 || demo.Field.Shape != "helix" {
		t.Fatalf("default export changed: field=%+v playing=%v", demo.Field, demo.Playing)
	}
}
