package borealis

import (
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// relativeLuminance implements the WCAG 2.x definition over sRGB channels.
func relativeLuminance(c color.NRGBA) float64 {
	channel := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
}

func contrastRatio(a, b color.NRGBA) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func TestThemeContrast(t *testing.T) {
	type check struct {
		name     string
		ink, bg  color.NRGBA
		required float64
	}
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{
		{"dark", Dark()},
		{"light", Light()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th := tc.theme
			checks := []check{
				{"body ink on background", th.Foreground, th.Background, 7},
				{"body ink on card", th.CardForeground, th.Card, 7},
				{"body ink on popover", th.PopoverForeground, th.Popover, 7},
				{"body ink on sidebar", th.SidebarForeground, th.Sidebar, 7},
				{"muted caption on background", th.MutedForeground, th.Background, 4.5},
				{"muted caption on card", th.MutedForeground, th.Card, 4.5},
				{"muted caption on sidebar", th.MutedForeground, th.Sidebar, 4.5},
				{"primary button text", th.PrimaryForeground, th.Primary, 4.5},
				{"destructive button text", th.DestructiveForeground, th.Destructive, 4.5},
				{"destructive text on background", th.Destructive, th.Background, 3},
				{"destructive text on card", th.Destructive, th.Card, 3},
				{"accent action text", th.AccentForeground, th.Accent, 4.5},
				{"secondary action text", th.SecondaryForeground, th.Secondary, 4.5},
				{"sidebar action text", th.SidebarAccentForeground, th.SidebarAccent, 4.5},
				{"focus ring on background", th.Ring, th.Background, 3},
				{"focus ring on card", th.Ring, th.Card, 3},
				{"border on card", th.Border, th.Card, 1.35},
				{"input edge on card", th.Input, th.Card, 1.5},
			}
			for _, c := range checks {
				got := contrastRatio(c.ink, c.bg)
				if got+1e-9 < c.required {
					t.Errorf("%s contrast %.2f < %.2f", c.name, got, c.required)
				}
			}
		})
	}
}

// TestDesktopGeometry keeps the compact desktop scale explicit.
func TestDesktopGeometry(t *testing.T) {
	if Metrics.ControlHeight != 32 || Metrics.ButtonHeight != 32 || Metrics.ToggleHeight != 32 {
		t.Fatalf("action height = %v/%v/%v, want 32", Metrics.ControlHeight, Metrics.ButtonHeight, Metrics.ToggleHeight)
	}
	if Metrics.ControlRadius != 6 || Metrics.TextareaHeight != 88 || Metrics.SliderHeight != 22 ||
		Metrics.ProgressHeight != 6 || Metrics.CheckboxSize != 16 ||
		Metrics.SwitchWidth != 34 || Metrics.SwitchHeight != 20 || Metrics.EditorFontSize != 13 {
		t.Fatalf("compact desktop metrics lost: %+v", Metrics)
	}
}

// Surfaces stay neutral enough to work behind documents, media and data.
// The iris accent carries interaction, rather than tinting the entire window.
func TestDesktopSurfacesAndAccent(t *testing.T) {
	for name, th := range map[string]fluidui.Theme{"dark": Dark(), "light": Light()} {
		for _, c := range []color.NRGBA{th.Background, th.Card, th.Popover, th.Sidebar} {
			if int(max(c.R, c.G, c.B))-int(min(c.R, c.G, c.B)) > 16 {
				t.Errorf("%s surface #%02X%02X%02X is too saturated", name, c.R, c.G, c.B)
			}
		}
		if th.Primary.B <= th.Primary.R || th.Primary.R <= th.Primary.G {
			t.Errorf("%s primary #%02X%02X%02X lost its iris hue", name, th.Primary.R, th.Primary.G, th.Primary.B)
		}
		if th.SidebarAccent != th.Accent || th.SidebarAccentForeground != th.AccentForeground {
			t.Errorf("%s sidebar selection must share the selection roles", name)
		}
	}
}

func TestThemeModesAndSurfaces(t *testing.T) {
	d, l := Dark(), Light()
	if !d.Dark {
		t.Fatal("borealis.Dark() must set Theme.Dark")
	}
	if l.Dark {
		t.Fatal("borealis.Light() must clear Theme.Dark")
	}
	for _, th := range []struct {
		name string
		t    fluidui.Theme
	}{{"dark", d}, {"light", l}} {
		if th.t.Corner(fluidui.RadiusMD) != Metrics.ControlRadius {
			t.Fatalf("%s: medium corner %v must match the control radius %v", th.name, th.t.Corner(fluidui.RadiusMD), Metrics.ControlRadius)
		}
		if err := th.t.Validate(); err != nil {
			t.Fatalf("%s: %v", th.name, err)
		}
		if th.t.SidebarPrimary != th.t.Primary || th.t.SidebarPrimaryForeground != th.t.PrimaryForeground {
			t.Fatalf("%s: sidebar primary must track the primary action", th.name)
		}
		if th.t.SidebarRing != th.t.Ring || th.t.SidebarBorder == th.t.Sidebar {
			t.Fatalf("%s: sidebar ring/border not wired", th.name)
		}
		if len(th.t.Chart) != 5 || th.t.Chart[0] != th.t.Primary || th.t.Chart[3] != th.t.Destructive {
			t.Fatalf("%s: chart series lost its semantic order", th.name)
		}
		seen := map[color.NRGBA]bool{}
		for i, ink := range th.t.Chart {
			if seen[ink] {
				t.Fatalf("%s: chart colour %d duplicates another series", th.name, i)
			}
			seen[ink] = true
		}
	}
	// Dark must be layered: base < sidebar/card < popover, all distinct.
	darkSurfaces := []color.NRGBA{d.Background, d.Card, d.Popover, d.Sidebar, d.Muted, d.Secondary}
	for i := range darkSurfaces {
		for j := i + 1; j < len(darkSurfaces); j++ {
			if darkSurfaces[i] == darkSurfaces[j] {
				t.Fatalf("dark surfaces %d and %d are identical", i, j)
			}
		}
	}
	if !(relativeLuminance(d.Background) < relativeLuminance(d.Sidebar) &&
		relativeLuminance(d.Sidebar) < relativeLuminance(d.Card) &&
		relativeLuminance(d.Card) < relativeLuminance(d.Popover)) {
		t.Fatalf("dark elevation is not monotonic: bg %.3f sidebar %.3f card %.3f popover %.3f",
			relativeLuminance(d.Background), relativeLuminance(d.Sidebar), relativeLuminance(d.Card), relativeLuminance(d.Popover))
	}
	// The dark base must be lifted off black so lit surfaces still read.
	if relativeLuminance(d.Background) < 0.008 {
		t.Fatalf("dark background is still near-black: %.4f", relativeLuminance(d.Background))
	}
	// Light must be paper under white cards, not a flat inversion.
	if !(relativeLuminance(l.Background) < relativeLuminance(l.Card)) {
		t.Fatal("light background must sit below cards")
	}
	if l.Card != (color.NRGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Fatal("light cards must be pure paper white")
	}
	if l.Sidebar == l.Background || l.Sidebar == l.Card {
		t.Fatal("light sidebar needs its own tinted neutral")
	}
	// Same semantic role, different light; the two modes must not share tokens.
	tokens := []struct {
		name     string
		d, light color.NRGBA
	}{
		{"background", d.Background, l.Background},
		{"surface", d.Card, l.Card},
		{"text", d.Foreground, l.Foreground},
		{"primary", d.Primary, l.Primary},
		{"muted text", d.MutedForeground, l.MutedForeground},
		{"destructive", d.Destructive, l.Destructive},
		{"border", d.Border, l.Border},
		{"ring", d.Ring, l.Ring},
	}
	for _, token := range tokens {
		if token.d == token.light {
			t.Errorf("%s is identical in both modes", token.name)
		}
	}
}

func TestThemeSemanticColorsDistinct(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{{"dark", Dark()}, {"light", Light()}} {
		th := tc.theme
		// Inked roles must never collapse into one value: a foreground equal to
		// the primary or destructive fill would silently erase button labels.
		roles := []struct {
			name string
			ink  color.NRGBA
		}{
			{"background", th.Background},
			{"foreground", th.Foreground},
			{"card", th.Card},
			{"popover", th.Popover},
			{"primary", th.Primary},
			{"secondary", th.Secondary},
			{"muted", th.Muted},
			{"accent", th.Accent},
			{"destructive", th.Destructive},
			{"border", th.Border},
			{"input", th.Input},
			{"ring", th.Ring},
			{"sidebar", th.Sidebar},
		}
		for i := range roles {
			for j := i + 1; j < len(roles); j++ {
				if roles[i].ink != roles[j].ink {
					continue
				}
				// Pure white cards and popovers are deliberate in light mode;
				// every other collision means a semantic role was lost.
				if tc.name == "light" && roles[i].name == "card" && roles[j].name == "popover" {
					continue
				}
				t.Errorf("%s: %s == %s", tc.name, roles[i].name, roles[j].name)
			}
		}
		// Primary and destructive share a value range but must never be confusable.
		if hueDistance(th.Primary, th.Destructive) < 60 {
			t.Errorf("%s: primary and destructive hues are too close", tc.name)
		}
	}
}

func TestMarkupPaletteContrast(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{{"dark", Dark()}, {"light", Light()}} {
		pal := fluidui.MarkupColors(tc.theme)
		tokens := []struct {
			name string
			ink  color.NRGBA
		}{
			{"tag", pal.Tag},
			{"attribute name", pal.AttributeName},
			{"attribute value", pal.AttributeValue},
			{"text", pal.Text},
			{"comment", pal.Comment},
			{"property", pal.Property},
			{"value", pal.Value},
			{"keyword", pal.Keyword},
			{"number", pal.Number},
			{"string", pal.String},
		}
		for _, token := range tokens {
			if got := contrastRatio(token.ink, tc.theme.Background); got < 3 {
				t.Errorf("%s: %s contrast %.2f < 3", tc.name, token.name, got)
			}
		}
		if pal.Selection.A != 255 || pal.Highlight.A != 255 {
			t.Errorf("%s: selection/highlight washes must be opaque", tc.name)
		}
	}
	if fluidui.MarkupColors(Dark()).Tag == fluidui.MarkupColors(Light()).Tag {
		t.Fatal("markup tag colour should adapt per theme")
	}
}

// hueDistance is a cheap RGB distance used to keep semantic colours from
// collapsing into each other.
func hueDistance(a, b color.NRGBA) int {
	diff := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return diff(a.R, b.R) + diff(a.G, b.G) + diff(a.B, b.B)
}

func TestActionColorsKeepSemantics(t *testing.T) {
	button := func(variant fluidui.Variant, kind fluidui.Kind) *fluidui.Widget {
		return &fluidui.Widget{Kind: kind, Variant: variant}
	}
	d := Dark()
	for _, tc := range []struct {
		name    string
		theme   fluidui.Theme
		widget  *fluidui.Widget
		checked bool
		bg, fg  color.NRGBA
	}{
		{"primary", d, button(fluidui.Default, fluidui.ButtonKind), false, d.Primary, d.PrimaryForeground},
		{"secondary", d, button(fluidui.Secondary, fluidui.ButtonKind), false, d.Secondary, d.SecondaryForeground},
		{"destructive", d, button(fluidui.Destructive, fluidui.ButtonKind), false, d.Destructive, d.DestructiveForeground},
		{"outline", d, button(fluidui.Outline, fluidui.ButtonKind), false, d.Card, d.Foreground},
		{"checked toggle", d, button(fluidui.Outline, fluidui.ToggleKind), true, d.Accent, d.AccentForeground},
		{"unchecked toggle", d, button(fluidui.Outline, fluidui.ToggleKind), false, d.Card, d.Foreground},
		// A selected dark tab lifts above the track without becoming an action.
		{"checked tab", d, button(fluidui.Default, fluidui.TabKind), true, d.Secondary, d.Foreground},
		{"checked light tab", Light(), button(fluidui.Default, fluidui.TabKind), true, Light().Card, Light().Foreground},
		{"unchecked tab", d, button(fluidui.Default, fluidui.TabKind), false, color.NRGBA{}, d.MutedForeground},
	} {
		bg, fg, _ := ActionColors(tc.theme, tc.widget, tc.checked)
		if bg != tc.bg || fg != tc.fg {
			t.Errorf("%s: got bg=%v fg=%v", tc.name, bg, fg)
		}
	}
	// Ghost actions must stay transparent until hover paints them.
	if bg, _, edge := ActionColors(d, button(fluidui.Ghost, fluidui.ButtonKind), false); bg.A != 0 || edge.A != 0 {
		t.Errorf("ghost action must not paint a body: bg=%v edge=%v", bg, edge)
	}
}

func TestMaterialsDifferByMode(t *testing.T) {
	d, l := Dark(), Light()
	if l.Dark {
		t.Fatal("light theme must not report dark")
	}
	if ShadowInk(d, .5).A <= ShadowInk(l, .5).A {
		t.Fatal("dark mode should cast deeper shadows than light mode")
	}
	// Clean surfaces keep shadows quiet; the old glass pass used 124-146 alpha.
	if ShadowInk(d, .20).A > 80 || ShadowInk(l, .10).A > 40 {
		t.Fatalf("shadows are too heavy: dark=%d light=%d", ShadowInk(d, .20).A, ShadowInk(l, .10).A)
	}
	if MaterialRim(d) == MaterialRim(l) {
		t.Fatal("per-mode rim light should differ")
	}
	if MaterialShade(d) == MaterialShade(l) {
		t.Fatal("per-mode wells should differ")
	}
}

// The legacy selection API keeps working while sharing one accent family.
func TestSelectionTokens(t *testing.T) {
	for name, th := range map[string]fluidui.Theme{"dark": Dark(), "light": Light()} {
		if SelectionGold(th) != th.Primary || SelectionRange(th) != th.Primary {
			t.Errorf("%s solid selections must share the action hue", name)
		}
		if SelectionRange(th) == th.Destructive {
			t.Errorf("%s selection range collapsed into destructive status", name)
		}
		if contrastRatio(th.PrimaryForeground, SelectionRange(th)) < 4.5 {
			t.Errorf("%s selected range label has insufficient contrast", name)
		}
	}
}
