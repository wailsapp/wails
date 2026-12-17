package gallery

import (
	"errors"
	"math"
	"testing"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestCatalogThemeSwitchPreservesExampleAndEditingState(t *testing.T) {
	c, err := NewComponentCatalog(NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Select("input"); err != nil {
		t.Fatal(err)
	}
	r, _ := gpuRoutingRenderer(t, 1200, 800, 1, c.Theme)
	c.UI.MeasureWidget = r.MeasureWidget
	c.OnThemeChange = r.SetTheme
	c.UI.Viewport = Rect{W: 1200, H: 800}
	if err := c.UI.Layout(c.UI.Viewport); err != nil {
		t.Fatal(err)
	}
	input := byID(c.UI, "demo-input")
	input.Text = "This draft survives theme changes"
	if err := c.UI.Focus(input.ID); err != nil {
		t.Fatal(err)
	}
	if err := c.UI.KeyDownWithModifiers(KeyA, Modifiers{Control: true}); err != nil {
		t.Fatal(err)
	}
	a, b, _ := c.UI.Selection(input.ID)
	page := byID(c.UI, "catalog-page")
	if err := c.UI.ScrollTo("catalog-navigation", 0, 300); err != nil {
		t.Fatal(err)
	}
	for _, preset := range ThemePresets() {
		for _, mode := range []ThemeMode{LightMode, DarkMode} {
			theme, _ := NewTheme(preset, mode)
			theme.Radius = 16
			if err := c.SetTheme(theme); err != nil {
				t.Fatal(err)
			}
			c.UI.Draw(r)
			x, y, _ := c.UI.Selection(input.ID)
			if byID(c.UI, input.ID) != input || byID(c.UI, "catalog-page") != page || input.Text != "This draft survives theme changes" || c.Selected() != "input" || c.UI.Focused() != input.ID || x != a || y != b {
				t.Fatal("theme change reconstructed or reset example state")
			}
			if byID(c.UI, "catalog-navigation").ScrollY != 300 || r.Theme != theme {
				t.Fatal("theme change reset scroll or failed to reach renderer")
			}
		}
	}
	// Exercise the real mode/preset/radius event handlers as well as the API.
	clickElement(t, c.UI, "catalog-theme")
	last := ThemePresets()[len(ThemePresets())-1]
	if c.Theme.Dark || c.Theme.Radius != 16 || byID(c.UI, "catalog-palette").Choice != string(last) {
		t.Fatal("mode toggle lost palette or radius")
	}
	byID(c.UI, "catalog-palette").OnEvent(Event{Type: Change, Value: "blue"})
	byID(c.UI, "catalog-radius").OnEvent(Event{Type: Change, Value: "0"})
	if c.Theme.Radius != 0 || byID(c.UI, "catalog-palette").Choice != "blue" || byID(c.UI, "catalog-page") != page {
		t.Fatal("theme controls did not retain example")
	}
}

func TestCatalogImportedPresetRadiusAndMode(t *testing.T) {
	c, err := NewComponentCatalog(NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	palette := byID(c.UI, "catalog-palette")
	palette.OnEvent(Event{Type: Change, Value: "neo-brutalism"})
	if c.Theme.Radius != 0 || byID(c.UI, "catalog-radius").Choice != "0" {
		t.Fatal("palette selection ignored its zero radius")
	}
	palette.OnEvent(Event{Type: Change, Value: "violet-bloom"})
	if math.Abs(c.Theme.Radius-22.4) > 1e-12 {
		t.Fatal("palette selection did not apply its larger radius")
	}
	byID(c.UI, "catalog-radius").OnEvent(Event{Type: Change, Value: "7.5"})
	byID(c.UI, "catalog-theme").OnEvent(Event{Type: Click})
	if !c.Theme.Dark || c.Theme.Radius != 7.5 || palette.Choice != "violet-bloom" {
		t.Fatal("mode switch lost radius adjustment or palette")
	}
	for _, option := range palette.Options {
		if option.Value == "neo-brutalism" {
			if option.Label != "Neo Brutalism" {
				t.Fatal("catalogue does not use upstream labels")
			}
			return
		}
	}
	t.Fatal("imported preset missing from native picker")
}

func TestCatalogThemeRejectsInvalidAndFailedApplication(t *testing.T) {
	theme := NeutralDark()
	theme.Radius = 7.5
	c, err := NewComponentCatalog(theme)
	if err != nil {
		t.Fatal(err)
	}
	if byID(c.UI, "catalog-radius").Choice != "7.5" {
		t.Fatal("custom radius absent")
	}
	before := c.Theme
	bad := before
	bad.Radius = math.Inf(1)
	if err := c.SetTheme(bad); err == nil || c.Theme != before {
		t.Fatal("invalid theme mutated catalogue")
	}
	want := errors.New("host unavailable")
	c.OnThemeChange = func(Theme) error { return want }
	if err := c.SetTheme(NeutralLight()); !errors.Is(err, want) || c.Theme != before || byID(c.UI, "catalog-theme").Text != "Light mode" {
		t.Fatal("failed host application mutated catalogue")
	}
}

func TestCatalogRejectedThemeEventRestoresControls(t *testing.T) {
	c, err := NewComponentCatalog(NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	old := c.Theme
	radius := byID(c.UI, "catalog-radius")
	radius.Choice = "invalid"
	radius.OnEvent(Event{Type: Change, Value: "invalid"})
	if c.Theme != old || radius.Choice != "10" {
		t.Fatal("invalid radius event changed theme or selection")
	}
	c.OnThemeChange = func(Theme) error { return errors.New("declined") }
	palette := byID(c.UI, "catalog-palette")
	palette.Choice = "blue"
	palette.OnEvent(Event{Type: Change, Value: "blue"})
	if c.Theme != old || palette.Choice != "neutral" {
		t.Fatal("rejected theme left stale selector")
	}
}
