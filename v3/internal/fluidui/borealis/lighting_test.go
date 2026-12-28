package borealis

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestUnlitThemeHasNoRig(t *testing.T) {
	if _, lit := rigOf(Dark()); lit {
		t.Fatal("Borealis as it comes is lit; every light off must be the flat look")
	}
}

func TestLampPointsAtTheLight(t *testing.T) {
	l, lit := lampOf(fluidui.Light{Intensity: 1, Angle: 90})
	if !lit || l.dx < .99 || l.dy > .01 || l.dy < -.01 {
		t.Fatalf("a light at 90 degrees points (%v, %v), want (1, 0)", l.dx, l.dy)
	}
	if l.ink.A != 255 || l.ink.R != 255 {
		t.Fatalf("the zero colour is %v, want white", l.ink)
	}
}

func TestTheStrongestLightIsTheKey(t *testing.T) {
	theme := Dark()
	theme.Lights = [fluidui.MaxLights]fluidui.Light{{Intensity: .4, Angle: 90}, {}, {Intensity: 1.5, Angle: -90}, {Intensity: .8}}
	g, lit := rigOf(theme)
	if !lit || g.n != 3 {
		t.Fatalf("three lights on gave a rig of %d", g.n)
	}
	if got := g.all(); got[0].amount != 1.5 || got[1].amount != .8 || got[2].amount != .4 {
		t.Fatalf("rig is %v, %v, %v; want strongest first", got[0].amount, got[1].amount, got[2].amount)
	}
}
