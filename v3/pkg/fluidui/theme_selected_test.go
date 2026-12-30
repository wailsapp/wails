package fluidui

import "testing"

// A chosen row has to read as chosen with the pointer elsewhere, whatever the palette.
func TestAChosenRowStandsOutInEveryPalette(t *testing.T) {
	for _, preset := range ThemePresets() {
		for _, mode := range []ThemeMode{LightMode, DarkMode} {
			theme, err := NewTheme(preset, mode)
			if err != nil {
				t.Fatal(err)
			}
			fill := theme.Selected()
			if ratio := contrast(fill, theme.Background); ratio < 1.15 {
				t.Errorf("%s dark=%v: %.2f from the background", preset, theme.Dark, ratio)
			}
			if ratio := contrast(fill, theme.Foreground); ratio < selectedInkContrast {
				t.Errorf("%s dark=%v: text at %.2f on the fill", preset, theme.Dark, ratio)
			}
		}
	}
}

// Primary can be set to anything, and a custom theme often sets nothing else.
func TestAChosenRowStandsOutOnAPalePrimary(t *testing.T) {
	theme := NeutralLight()
	theme.Primary = RGB(0xfff2b3)
	if ratio := contrast(theme.Selected(), theme.Background); ratio < selectedContrast {
		t.Fatalf("%.2f from the background", ratio)
	}
}
