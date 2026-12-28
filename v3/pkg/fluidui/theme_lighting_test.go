package fluidui

import (
	"image/color"
	"testing"
)

func TestMixLightEndsAreTheLights(t *testing.T) {
	first := Light{Intensity: 1, Angle: 0}
	second := Light{Intensity: .5, Angle: 315, Color: color.NRGBA{R: 255, G: 220, B: 180, A: 255}}
	if got := mixLight(first, second, 1); got != second {
		t.Fatalf("finished morph is %+v, want %+v", got, second)
	}
	if got := mixLight(first, second, 0); got != first {
		t.Fatalf("unstarted morph is %+v, want %+v", got, first)
	}
	// 0 to 315 is a turn of 45 to the left, not 315 to the right.
	if got := mixLight(first, second, .5); got.Angle != -22.5 || got.Intensity != .75 {
		t.Fatalf("halfway is %+v, want angle -22.5 and intensity .75", got)
	}
}

func TestMixLightComingOnKeepsItsPlace(t *testing.T) {
	on := Light{Intensity: 1, Angle: 90, Color: color.NRGBA{R: 190, G: 215, B: 255, A: 255}}
	got := mixLight(Light{}, on, .5)
	if got.Angle != 90 || got.Color != on.Color || got.Intensity != .5 {
		t.Fatalf("a light coming on halfway is %+v; it should only be dimmer than %+v", got, on)
	}
}

func TestMixThemeMixesTheLight(t *testing.T) {
	first, second := Theme{}, Theme{Lights: [MaxLights]Light{{Intensity: 1}}}
	if got := MixTheme(first, second, .25).Lights[0].Intensity; got != .25 {
		t.Fatalf("a quarter of the way the light is %v, want .25", got)
	}
}

func TestLitIsAnyLightOn(t *testing.T) {
	var theme Theme
	if theme.Lit() {
		t.Fatal("the zero theme is lit")
	}
	theme.Lights[3].Intensity = .5
	if !theme.Lit() {
		t.Fatal("a theme with its fourth light on is not lit")
	}
}
