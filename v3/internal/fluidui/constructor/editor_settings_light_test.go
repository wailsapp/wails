package constructor

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestConstructorAsItComesHasOneLight(t *testing.T) {
	lights := DefaultSettings().lights()
	if lights[0].Intensity != 1 {
		t.Fatalf("the first light is %+v, want a normal one", lights[0])
	}
	for _, l := range lights[1:] {
		if l.Intensity != 0 {
			t.Fatalf("lights %+v, want only the first on", lights)
		}
	}
}

func TestLightSettingsDropWhatCannotBeDrawn(t *testing.T) {
	lights := []viewdoc.LightSettings{{Intensity: 1}, {Intensity: 0}, {Intensity: 9}, {Intensity: .5, Color: "not a colour"}, {Intensity: .5, Angle: 90}, {Intensity: .5}, {Intensity: .5}, {Intensity: .5}}
	got := Settings{Lights: lights}.valid().Lights
	if len(got) != fluidui.MaxLights || got[0].Intensity != 1 || got[1].Angle != 90 {
		t.Fatalf("kept %+v", got)
	}
}

// A settings file from before the lights were numbers has them under another name:
// it opens with the lights as they come rather than with none.
func TestOldLightSettingsOpenAsTheDefault(t *testing.T) {
	settings := DefaultSettings()
	if err := json.Unmarshal([]byte(`{"look":"classic","lights":[{"strength":"normal","from":"above-left","colour":"cool","height":"high"}]}`), &settings); err != nil {
		t.Fatal(err)
	}
	if got := settings.valid().Lights; len(got) != 1 || got[0] != (viewdoc.LightSettings{Intensity: 1}) {
		t.Fatalf("lights %+v, want the default", got)
	}
	// None, kept, stays none.
	settings = DefaultSettings()
	if err := json.Unmarshal([]byte(`{"chromeLights":[]}`), &settings); err != nil {
		t.Fatal(err)
	}
	if got := settings.valid().Lights; len(got) != 0 {
		t.Fatalf("lights %+v, want none", got)
	}
}

func TestThePadPlacesALight(t *testing.T) {
	for _, c := range []struct {
		x, y, angle, height float64
	}{
		{0, -1, 0, padLowest}, // above, at the rim: as low as a light goes
		{1, 0, 90, padLowest},
		{-1, 0, -90, padLowest},
		{0, 1, 180, padLowest},
		{0, -padInner, 0, 0},               // on the inner ring: as high as a light goes
		{0, -.1, 0, 0},                     // inside it too
		{-(1 + padInner) / 2, 0, -90, .65}, // halfway out: middling
	} {
		angle, height := padLight(c.x, c.y, 30)
		if angle != c.angle || math.Abs(height-c.height) > .051 {
			t.Errorf("(%v, %v) gave %v° at %v, want %v° at %v", c.x, c.y, angle, height, c.angle, c.height)
		}
		if height == 0 {
			continue
		}
		// And back: where the light is drawn is where it was put.
		x, y := padPoint(angle, height)
		if d := math.Hypot(c.x, c.y); math.Abs(math.Hypot(x, y)-min(1, d)) > .04 {
			t.Errorf("%v° at %v is drawn %v from the middle, want %v", angle, height, math.Hypot(x, y), d)
		}
	}
	if angle, _ := padLight(.5, -.5, 30); angle != 45 {
		t.Fatalf("above right is %v°, want 45", angle)
	}
	if angle, _ := padLight(0, 0, 30); angle != 30 {
		t.Fatalf("the middle turned the light to %v°, want it to keep 30°", angle)
	}
	if got := normalAngle(-180); got != 180 {
		t.Fatalf("-180° is written %v, want 180", got)
	}
}

func TestANewLightFillsFromTheOtherSide(t *testing.T) {
	if l := newLight(nil); l != (viewdoc.LightSettings{Intensity: 1}) {
		t.Fatalf("the first light is %+v", l)
	}
	if l := newLight([]viewdoc.LightSettings{{Intensity: 1, Angle: -45}}); l.Angle != 135 || l.Intensity != .5 {
		t.Fatalf("the second light is %+v, want a soft one at 135°", l)
	}
}
