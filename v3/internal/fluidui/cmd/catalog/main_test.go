package main

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"testing"
)

func TestCaptureRequiresExplicitSoftware(t *testing.T) {
	for _, paths := range [][2]string{{"frame.png", ""}, {"", "all"}} {
		if err := validate(1200, 800, 1, 0, false, paths[0], paths[1]); err == nil {
			t.Fatal("hardware readback allowed")
		}
		if err := validate(1200, 800, 1, 0, true, paths[0], paths[1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := validate(1200, 800, 1, 0, true, "frame.png", "all"); err == nil {
		t.Fatal("ambiguous output accepted")
	}
	for _, scale := range []float64{math.NaN(), math.Inf(1), 0, 3} {
		if validate(1200, 800, scale, 0, false, "", "") == nil {
			t.Fatal("invalid scale accepted")
		}
	}
}

func TestPresetRadiusAndExplicitCLIOverride(t *testing.T) {
	for _, tc := range []struct {
		preset, radius string
		want           float64
	}{
		{"neutral", "", 10}, {"neo-brutalism", "", 0}, {"catppuccin", "", 5.6},
		{"catppuccin", "0", 0}, {"neo-brutalism", "7.5", 7.5},
	} {
		theme, err := catalogTheme(tc.preset, fluidui.DarkMode, tc.radius)
		if err != nil || math.Abs(theme.Radius-tc.want) > 1e-12 || !theme.Dark {
			t.Fatalf("theme %s radius %q: %+v, %v", tc.preset, tc.radius, theme, err)
		}
	}
	for _, radius := range []string{"invalid", "-1", "NaN", "+Inf", "16385"} {
		if _, err := catalogTheme("catppuccin", fluidui.LightMode, radius); err == nil {
			t.Fatalf("invalid radius %q accepted", radius)
		}
	}
}
