package fluidui

import (
	"image/color"
	"math"
	"testing"
)

func TestThemePresetsAreCompleteIndependentValues(t *testing.T) {
	presets := ThemePresets()
	if len(presets) != 66 {
		t.Fatalf("presets = %d", len(presets))
	}
	for _, preset := range presets {
		for _, mode := range []ThemeMode{LightMode, DarkMode} {
			theme, err := NewTheme(preset, mode)
			if err != nil {
				t.Fatal(err)
			}
			if err := theme.Validate(); err != nil {
				t.Fatal(err)
			}
			if theme.Dark != (mode == DarkMode) {
				t.Fatalf("incorrect mode/radius: %s", preset)
			}
			if theme.CardForeground.A == 0 || theme.SecondaryForeground.A == 0 || theme.SidebarForeground.A == 0 || theme.Chart[4].A == 0 {
				t.Fatalf("missing semantic tokens: %s", preset)
			}
			original := theme
			theme.Primary, theme.Chart[0], theme.Radius = color.NRGBA{}, color.NRGBA{}, 0
			next, _ := NewTheme(preset, mode)
			if next != original {
				t.Fatal("preset exposes mutable storage")
			}
		}
	}
	presets[0] = "changed"
	if ThemePresets()[0] != ThemeNeutral {
		t.Fatal("preset enumeration exposes shared storage")
	}
	if NeutralLight() != themePresets[ThemeNeutral][LightMode] || NeutralDark() != themePresets[ThemeNeutral][DarkMode] {
		t.Fatal("legacy constructors diverged")
	}
}

func TestTweakcnPresetValues(t *testing.T) {
	for _, tc := range []struct {
		preset                                     ThemePreset
		mode                                       ThemeMode
		background, primary, destructiveForeground color.NRGBA
		radius                                     float64
	}{
		{ThemeCatppuccin, LightMode, RGB(0xeff1f5), RGB(0x8839ef), RGB(0xffffff), 5.6},
		{ThemeCatppuccin, DarkMode, RGB(0x181825), RGB(0xcba6f7), RGB(0x1e1e2e), 5.6},
		{ThemeNeoBrutalism, LightMode, RGB(0xffffff), RGB(0xff3333), RGB(0xffffff), 0},
	} {
		theme, err := NewTheme(tc.preset, tc.mode)
		if err != nil {
			t.Fatal(err)
		}
		if theme.Background != tc.background || theme.Primary != tc.primary || theme.DestructiveForeground != tc.destructiveForeground || math.Abs(theme.Radius-tc.radius) > 1e-12 {
			t.Fatalf("unexpected imported values for %s/%d: %+v", tc.preset, tc.mode, theme)
		}
	}
	if ThemeNeoBrutalism.Label() != "Neo Brutalism" || ThemeT3Chat.Label() != "T3 Chat" || ThemePreset("custom").Label() != "custom" {
		t.Fatal("preset labels lost upstream spelling")
	}
	seen := map[ThemePreset]bool{}
	for _, preset := range ThemePresets() {
		if seen[preset] || preset.Label() == "" {
			t.Fatalf("invalid preset entry %q", preset)
		}
		seen[preset] = true
	}
}

func TestThemeValidationAndRadiusScale(t *testing.T) {
	for _, mode := range []ThemeMode{2, 255} {
		if _, err := NewTheme(ThemeNeutral, mode); err == nil {
			t.Fatal("invalid mode accepted")
		}
	}
	if _, err := NewTheme("missing", LightMode); err == nil {
		t.Fatal("unknown preset accepted")
	}
	theme := NeutralLight()
	for _, radius := range []float64{-1, math.NaN(), math.Inf(1), 16385} {
		theme.Radius = radius
		if err := theme.Validate(); err == nil {
			t.Fatal("invalid radius accepted")
		}
	}
	theme.Radius = 10
	for size, want := range []float64{6, 8, 10, 14, 18, 22, 26} {
		if got := theme.Corner(CornerRadius(size)); math.Abs(got-want) > 1e-12 {
			t.Fatalf("radius %d = %g", size, got)
		}
	}
	theme.Radius = 0
	for size := RadiusSM; size <= Radius4XL; size++ {
		if theme.Corner(size) != 0 {
			t.Fatal("zero radius not square")
		}
	}
	theme.Primary = color.NRGBA{}
	if err := theme.Validate(); err != nil {
		t.Fatal("transparent token rejected")
	}
}

func TestNeutralColorsAndChartOverrides(t *testing.T) {
	dark := NeutralDark()
	if dark.Background != RGB(0x0a0a0a) || dark.Border != (color.NRGBA{255, 255, 255, 26}) || dark.Input != (color.NRGBA{255, 255, 255, 38}) {
		t.Fatal("neutral baseline changed")
	}
	theme := NeutralLight()
	theme.Chart = [5]color.NRGBA{RGB(0x102030), RGB(0x213141), RGB(0x324252), RGB(0x435363), RGB(0x546474)}
	for i := 0; i < 12; i++ {
		if chartPalette(theme, i) != theme.Chart[i%5] {
			t.Fatal("chart ignored theme palette")
		}
	}
	options := &ChartOptions{Series: []ChartSeries{{Color: RGB(0x123456), DarkColor: RGB(0xabcdef)}}}
	if chartColor(options, theme, 0) != RGB(0x123456) {
		t.Fatal("chart colour override lost")
	}
	theme.Dark = true
	if chartColor(options, theme, 0) != RGB(0xabcdef) {
		t.Fatal("dark chart override lost")
	}
}

// Every preset's focus ring keeps 3:1 against the surfaces it is drawn on, in
// light and dark, as WCAG asks of a focus indicator.
func TestEveryPresetsFocusRingMeetsThreeToOne(t *testing.T) {
	for preset, modes := range themePresets {
		for _, theme := range modes {
			for name, surface := range map[string]color.NRGBA{"background": theme.Background, "card": theme.Card, "muted": theme.Muted, "popover": theme.Popover} {
				if ratio := contrast(theme.Ring, surface); ratio < 3 {
					t.Errorf("%s dark=%t: ring %v on %s %v is %.2f:1", preset, theme.Dark, theme.Ring, name, surface, ratio)
				}
			}
			if ratio := contrast(theme.SidebarRing, theme.Sidebar); ratio < 3 {
				t.Errorf("%s dark=%t: sidebar ring %v on %v is %.2f:1", preset, theme.Dark, theme.SidebarRing, theme.Sidebar, ratio)
			}
		}
	}
}
