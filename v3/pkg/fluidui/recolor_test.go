package fluidui

import (
	"image/color"
	"testing"
)

// A Recolor that names a theme colour is read as the widget draws, so a button under
// one takes the new theme's colour the frame the theme changes, and so does a button
// in a nested one, which is not recoloured twice.
func TestRecolorFollowsTheTheme(t *testing.T) {
	light, dark := NeutralLight(), NeutralDark()
	light.Destructive, dark.Destructive = rgb(0xd42a35), rgb(0xff6b6b)
	light.Muted, dark.Muted = rgb(0xeeeeee), rgb(0x333333)
	app := NewUI()
	addWidget(t, app, &Widget{ID: "parent", Kind: FlexKind, Recolor: &Recolor{Fill: ColorDestructive},
		Flex: &FlexStyle{Width: Px(260), Height: Px(160), Direction: Column, Gap: 8, AlignItems: AlignStart}})
	addWidget(t, app, &Widget{ID: "inherited", Parent: "parent", Kind: ButtonKind, Text: "Inherited", Flex: &FlexStyle{Width: Px(100), Height: Px(32)}})
	addWidget(t, app, &Widget{ID: "inner", Parent: "parent", Kind: FlexKind, Recolor: &Recolor{Ink: ColorPrimary}, Flex: &FlexStyle{Width: Px(120), Height: Px(40)}})
	addWidget(t, app, &Widget{ID: "nested", Parent: "inner", Kind: ButtonKind, Text: "Nested", Flex: &FlexStyle{Width: Px(100), Height: Px(32)}})
	gpu := &themeGPU{recordingGPU: recordingGPU{opacity: 1}}
	r, err := newGPURenderer(480, 240, 1, light, gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for _, theme := range []Theme{light, dark} {
		gpu.painted = nil
		if err := r.SetTheme(theme); err != nil {
			t.Fatal(err)
		}
		app.Draw(r)
		for _, id := range []string{"inherited", "nested"} {
			b, _ := app.Bounds(id)
			found := false
			for _, fill := range gpu.painted {
				found = found || fill.bounds == b && fill.ink == theme.Destructive
			}
			if !found {
				t.Fatalf("dark %v: %s did not paint with the theme's destructive colour: %+v", theme.Dark, id, gpu.painted)
			}
		}
		// What a nested Recolor reads is the palette its parent gives it.
		inner := app.widgetTheme(app.byID["nested"], app.widgetTheme(app.byID["inner"], theme))
		if inner.Foreground != theme.Destructive || inner.Primary != theme.Destructive {
			t.Fatalf("dark %v: nested palette %v, %v", theme.Dark, inner.Foreground, inner.Primary)
		}
	}
}

// Both colours of a Recolor are read from the palette it changes, before either
// changes it, and a colour that is no ThemeColor stays as it is.
func TestRecolorReadsThePaletteItChanges(t *testing.T) {
	theme := NeutralLight()
	got := (&Recolor{Fill: ColorMuted, Ink: ColorPrimary}).Over(theme)
	if got.Primary != theme.Muted || got.Card != theme.Muted || got.Foreground != theme.Primary || got.PrimaryForeground != theme.Primary {
		t.Fatalf("got fill %v and ink %v", got.Primary, got.Foreground)
	}
	red := color.NRGBA{R: 255, A: 255}
	if got := (&Recolor{Ink: red}).Over(theme); got.Foreground != red || got.Background != theme.Background {
		t.Fatalf("plain ink: %+v", got)
	}
	if got := (*Recolor)(nil).Over(theme); got != theme {
		t.Fatal("a nil Recolour changed the palette")
	}
	// A child drawn with its parent's palette as the fallback is not recoloured again.
	app := NewUI()
	addWidget(t, app, &Widget{ID: "parent", Kind: FlexKind, Recolor: &Recolor{Fill: ColorMuted, Ink: ColorPrimary}})
	addWidget(t, app, &Widget{ID: "child", Parent: "parent", Kind: TextKind})
	app.renderTheme = theme
	parent := app.widgetTheme(app.byID["parent"], theme)
	if child := app.widgetTheme(app.byID["child"], parent); child != parent || child.Foreground != theme.Primary {
		t.Fatalf("child ink %v, parent's %v", child.Foreground, parent.Foreground)
	}
}

// A shadow's theme colour is read where the surface is drawn, and the widget's own
// shadows keep naming it.
func TestShadowThemeColorFollowsTheTheme(t *testing.T) {
	style := SurfaceStyle{Shadows: []BoxShadow{{Y: 2, Blur: 4, Color: color.NRGBA{A: 40}}, {Y: 1, Blur: 2, Theme: ColorPrimary}}}
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		resolved := resolveSurface(style, theme)
		if resolved.Shadows[1].Color != theme.Primary || resolved.Shadows[1].Theme != 0 || resolved.Shadows[0].Color != (color.NRGBA{A: 40}) {
			t.Fatalf("dark %v: %+v", theme.Dark, resolved.Shadows)
		}
	}
	if style.Shadows[1].Theme != ColorPrimary || style.Shadows[1].Color != (color.NRGBA{}) {
		t.Fatal("resolving changed the widget's own shadow")
	}
}

// An icon's ThemeColor is the colour of the theme it draws in, not the neutral
// light theme's that reading it as a plain colour gives.
func TestIconThemeColorIsTheThemes(t *testing.T) {
	dark := NeutralDark()
	if got := colorIn(ColorPrimary, dark); got != dark.Primary {
		t.Fatalf("got %v, want %v", got, dark.Primary)
	}
}
