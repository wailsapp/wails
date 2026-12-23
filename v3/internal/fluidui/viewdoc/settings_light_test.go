package viewdoc

import (
	"encoding/json"
	"image/color"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestThemeLightsRoundTripAndApply(t *testing.T) {
	var settings ThemeSettings
	if err := json.Unmarshal([]byte(`{"family":"borealis","lights":[{"intensity":1.6,"angle":-40,"color":"#ffd9b0","height":0.6},{"intensity":0.5,"angle":120}],"future":true}`), &settings); err != nil {
		t.Fatal(err)
	}
	if len(settings.Lights) != 2 || settings.Lights[0].Intensity != 1.6 || settings.Lights[1].Angle != 120 {
		t.Fatalf("lights read as %+v", settings.Lights)
	}
	theme, err := settings.Apply(fluidui.NeutralDark())
	if err != nil {
		t.Fatal(err)
	}
	key, fill := theme.Lights[0], theme.Lights[1]
	if key.Intensity != 1.6 || key.Angle != -40 || key.Height != .6 || key.Color != (color.NRGBA{R: 0xff, G: 0xd9, B: 0xb0, A: 0xff}) {
		t.Fatalf("applied key light is %+v", key)
	}
	if fill.Intensity != .5 || fill.Angle != 120 || theme.Lights[2].Intensity != 0 {
		t.Fatalf("applied lights are %+v", theme.Lights)
	}
	data, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"lights":[{"intensity":1.6,"color":"#ffd9b0","angle":-40,"height":0.6},{"intensity":0.5,"angle":120}]`, `"future":true`} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("written as %s, want %s in it", data, want)
		}
	}
}

func TestThemeWithoutLightsIsFlat(t *testing.T) {
	theme, err := ThemeSettings{}.Apply(fluidui.NeutralDark())
	if err != nil || theme.Lit() {
		t.Fatalf("no lights gave %+v, %v", theme.Lights, err)
	}
	data, _ := json.Marshal(ThemeSettings{Family: "borealis"})
	if strings.Contains(string(data), "light") {
		t.Fatalf("a theme with no lights writes %s", data)
	}
}

func TestThemeLightsOutOfRangeAreReported(t *testing.T) {
	five := make([]LightSettings, 5)
	for i := range five {
		five[i].Intensity = 1
	}
	for _, lights := range [][]LightSettings{{{Intensity: 3}}, {{Intensity: 1}, {Intensity: 1, Height: 2}}, {{Intensity: 1, Color: "not a colour"}}, five} {
		settings := ProjectSettings{Theme: ThemeSettings{Lights: lights}}
		issues := settings.Diagnostics()
		if len(issues) == 0 {
			t.Errorf("%+v reported nothing", lights)
		}
		if _, err := settings.Theme.Apply(fluidui.NeutralDark()); err == nil {
			t.Errorf("%+v applied", lights)
		}
	}
	issues := ProjectSettings{Theme: ThemeSettings{Lights: []LightSettings{{Intensity: 1}, {Intensity: 1, Height: 2}}}}.Diagnostics()
	if len(issues) != 1 || !strings.HasPrefix(issues[0], "theme.lights[1].height") {
		t.Fatalf("issues %q, want one naming theme.lights[1].height", issues)
	}
}
