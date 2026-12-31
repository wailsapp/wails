package fluidui

import (
	"image/color"
	"testing"
)

type themedFill struct {
	bounds  Rect
	ink     color.NRGBA
	opacity float64
}
type themeGPU struct {
	recordingGPU
	painted []themedFill
}

func (g *themeGPU) Fill(b Rect, radius float64, ink color.Color) {
	g.painted = append(g.painted, themedFill{b, color.NRGBAModel.Convert(ink).(color.NRGBA), g.opacity})
	g.recordingGPU.Fill(b, radius, ink)
}

func TestWidgetThemeInheritsOverridesAndRestoresNativePalette(t *testing.T) {
	base, outer, inner := NeutralLight(), NeutralDark(), NeutralLight()
	outer.Primary = rgb(0xd42a35)
	inner.Primary = rgb(0x246cda)
	app := NewUI()
	addWidget(t, app, &Widget{ID: "parent", Kind: FlexKind, Theme: &outer, Flex: &FlexStyle{Width: Px(260), Height: Px(160), Direction: Column, Gap: 8, AlignItems: AlignStart}})
	for _, w := range []*Widget{
		{ID: "inherited", Parent: "parent", Kind: ButtonKind, Text: "Inherited", Flex: &FlexStyle{Width: Px(100), Height: Px(32)}},
		{ID: "own", Parent: "parent", Kind: ButtonKind, Text: "Own", Theme: &inner, Flex: &FlexStyle{Width: Px(100), Height: Px(32)}},
		{ID: "disabled", Parent: "parent", Kind: ButtonKind, Text: "Disabled", Disabled: true, Flex: &FlexStyle{Width: Px(100), Height: Px(32)}},
		{ID: "outside", Kind: ButtonKind, Text: "Outside", Bounds: Rect{300, 0, 100, 32}},
	} {
		addWidget(t, app, w)
	}
	gpu := &themeGPU{recordingGPU: recordingGPU{opacity: 1}}
	r, err := newGPURenderer(480, 240, 1, base, gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	app.Draw(r)
	for _, want := range []struct {
		id      string
		ink     color.NRGBA
		opacity float64
	}{{"inherited", outer.Primary, 1}, {"own", inner.Primary, 1}, {"disabled", outer.Primary, .5}, {"outside", base.Primary, 1}} {
		b, _ := app.Bounds(want.id)
		found := false
		for _, fill := range gpu.painted {
			if fill.bounds == b && fill.ink == want.ink && fill.opacity == want.opacity {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s did not paint with correct palette/opacity: %+v", want.id, gpu.painted)
		}
	}
	if r.Theme != base {
		t.Fatal("widget theme escaped its paint scope")
	}
}

func TestWidgetThemeFollowsPortalMenuAndTooltip(t *testing.T) {
	base, palette := NeutralLight(), NeutralDark()
	palette.Popover = rgb(0x204b70)
	app := NewUI()
	addWidget(t, app, &Widget{ID: "parent", Kind: FlexKind, Theme: &palette, Flex: &FlexStyle{Width: Px(300), Height: Px(200)}})
	addWidget(t, app, &Widget{ID: "menu", Parent: "parent", Kind: ContextMenuKind, Bounds: Rect{10, 10, 100, 40}, Options: []SelectOption{{Value: "edit", Label: "Edit"}}, Tooltip: "Help"})
	gpu := &themeGPU{recordingGPU: recordingGPU{opacity: 1}}
	r, err := newGPURenderer(400, 300, 1, base, gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	app.Draw(r)
	if err := app.OpenContextMenu("menu", 40, 40); err != nil {
		t.Fatal(err)
	}
	gpu.painted = nil
	app.Draw(r)
	found := false
	for _, fill := range gpu.painted {
		if fill.ink == palette.Popover {
			found = true
		}
	}
	if !found || r.Theme != base {
		t.Fatal("portal menu lost inherited theme or leaked it")
	}
	app.CloseSelect()
	app.setFocus(app.byID["menu"], true)
	app.AnimationTime += 1
	app.StepTooltips()
	gpu.painted = nil
	app.drawTooltip(r)
	found = false
	bubble := palette.Foreground
	if palette.Dark {
		bubble = palette.Popover
	}
	for _, fill := range gpu.painted {
		if fill.ink == bubble {
			found = true
		}
	}
	if !found || r.Theme != base {
		t.Fatal("tooltip lost inherited theme or leaked it")
	}
}

func TestComponentEditCopiesThemeValue(t *testing.T) {
	app := NewUI()
	palette := NeutralDark()
	w := &Widget{ID: "styled", Kind: ButtonKind, Theme: &palette}
	if err := app.AddWidgets(w); err != nil {
		t.Fatal(err)
	}
	palette.Primary = rgb(0xff0000)
	if app.byID[w.ID].Theme.Primary == palette.Primary {
		t.Fatal("AddTree retained caller-owned theme pointer")
	}
	if err := app.Replace(w.ID, w); err != nil {
		t.Fatal(err)
	}
	palette.Primary = rgb(0x00ff00)
	if app.byID[w.ID].Theme.Primary == palette.Primary {
		t.Fatal("Replace retained caller-owned theme pointer")
	}
}
