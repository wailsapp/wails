package gallery

import (
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"image/color"
)

func addEffectsGallery(app *UI) {
	add := func(w *Widget) { galleryAdd(app, w) }
	add(&Widget{ID: "effects", Parent: "cards", Kind: FlexKind, Variant: Outline, Flex: &FlexStyle{Direction: Column, Grow: 1, Basis: Px(320), MinWidth: Px(260), Padding: AllEdges(20), Gap: 12}})
	add(&Widget{ID: "effects-title", Parent: "effects", Kind: TextKind, Text: "Surfaces and motion", Size: 16, Weight: 600, Flex: &FlexStyle{Height: Px(24), NoShrink: true}})
	add(&Widget{ID: "effects-materials", Parent: "effects", Kind: CustomKind, Flex: &FlexStyle{Height: Px(148), NoShrink: true}, Paint: paintEffectSurfaces})
	add(&Widget{ID: "effects-tabs", Parent: "effects", Kind: FlexKind, Flex: &FlexStyle{Gap: 4, Height: Px(32), NoShrink: true}})
	for i, label := range []string{"Overview", "Activity", "Details"} {
		add(&Widget{ID: "effects-tab-" + label, Parent: "effects-tabs", Kind: TabKind, Group: "effect-tabs", Text: label, Variant: Line, Checked: i == 0, Flex: &FlexStyle{Grow: 1, Basis: Px(0), Height: Px(28)}})
	}
	loading := &LoadingOptions{Active: true, Radius: 8}
	add(&Widget{ID: "effects-loaded", Parent: "effects", Kind: CustomKind, Loading: loading, Flex: &FlexStyle{Height: Px(40), NoShrink: true}, Paint: func(r *Renderer, b Rect) {
		r.Fill(b, 8, r.Theme.Muted)
		r.Text(b, "Content is ready", 14, 500, r.Theme.Foreground, true)
	}})
	add(&Widget{ID: "effects-load", Parent: "effects", Kind: ButtonKind, Variant: Outline, Text: "Toggle loading", Icons: IconSlots{Leading: lucide.RefreshCw}, Flex: &FlexStyle{Height: Px(32), NoShrink: true}, OnEvent: func(e Event) {
		if e.Type == Click {
			loading.Active = !loading.Active
		}
	}})
	add(&Widget{ID: "effects-reduce", Parent: "effects", Kind: ToggleKind, Text: "Reduce motion", Icons: IconSlots{Leading: lucide.Accessibility}, Flex: &FlexStyle{Height: Px(28), NoShrink: true}, OnEvent: func(e Event) {
		if e.Type == Change {
			app.ReducedMotion = e.Value.(bool)
		}
	}})
	addTransformGallery(app)
	add(&Widget{ID: "effects-accordion", Parent: "effects", Kind: AccordionKind, Group: "effects-help", Text: "How do these effects work?", Content: "Go owns state and timing. The GPU renders surfaces, masks and composition.", Flex: &FlexStyle{Height: Px(48), NoShrink: true}})
}

func paintEffectSurfaces(r *Renderer, b Rect) {
	width := (b.W - 12) / 2
	for i, label := range []string{"Raised", "Inset", "Gradient fill", "Gradient border"} {
		box := Rect{b.X + float64(i%2)*(width+12), b.Y + 8 + float64(i/2)*72, width, 60}
		style := SurfaceStyle{Radius: 10, Fill: Paint{Color: r.Theme.Card}, Border: Paint{Color: r.Theme.Border}, BorderWidth: 1}
		ink := r.Theme.Foreground
		switch i {
		case 0:
			style.Shadows = Elevation(2)
			if r.Theme.Dark {
				style.Fill.Color = mixColor(r.Theme.Card, r.Theme.Foreground, .08)
				style.Border.Color = color.NRGBAModel.Convert(alpha(r.Theme.Foreground, .18)).(color.NRGBA)
				style.Shadows = []BoxShadow{{Y: 4, Blur: 12, Spread: -2, Color: color.NRGBAModel.Convert(alpha(rgb(0), .6)).(color.NRGBA)}, {Y: 1, Color: color.NRGBAModel.Convert(alpha(rgb(0xffffff), .06)).(color.NRGBA), Inset: true}}
			}
		case 1:
			style.Fill.Color = r.Theme.Muted
			style.Shadows = []BoxShadow{{Y: 2, Blur: 6, Color: color.NRGBAModel.Convert(alpha(rgb(0), .18)).(color.NRGBA), Inset: true}}
			if r.Theme.Dark {
				style.Fill.Color = mixColor(r.Theme.Card, r.Theme.Background, .5)
				style.Shadows = []BoxShadow{{Y: 3, Blur: 8, Color: color.NRGBAModel.Convert(alpha(rgb(0), .65)).(color.NRGBA), Inset: true}, {Y: -1, Color: color.NRGBAModel.Convert(alpha(rgb(0xffffff), .08)).(color.NRGBA), Inset: true}}
			}
		case 2:
			// Deliberately distinct hues demonstrate the fill independently of its edge.
			style.Fill.Gradient = &Gradient{X1: 1, Y1: .25, Stops: []ColorStop{{Offset: 0, Color: rgb(0x0f766e)}, {Offset: 1, Color: rgb(0x1d4ed8)}}}
			style.Border.Color = color.NRGBAModel.Convert(alpha(rgb(0xffffff), .2)).(color.NRGBA)
			ink = rgb(0xffffff)
		case 3:
			style.BorderWidth = 2
			style.Border.Gradient = &Gradient{X1: 1, Stops: []ColorStop{{Offset: 0, Color: rgb(0x0d9488)}, {Offset: .5, Color: rgb(0x3b82f6)}, {Offset: 1, Color: rgb(0x8b5cf6)}}}
			if r.Theme.Dark {
				style.Border.Gradient.Stops = []ColorStop{{Offset: 0, Color: rgb(0x2dd4bf)}, {Offset: .5, Color: rgb(0x60a5fa)}, {Offset: 1, Color: rgb(0xa78bfa)}}
			}
		}
		_ = r.DrawSurface(box, style)
		r.Text(box, label, 12, 500, ink, true)
	}
}

func addTransformGallery(app *UI) {
	panel := &Widget{ID: "effects-transform", Parent: "effects", Kind: FlexKind, Variant: Outline,
		Transform: &Transform{}, Flex: &FlexStyle{Direction: Column, Height: Px(88), Padding: AllEdges(10), Gap: 8, NoShrink: true}}
	galleryAdd(app, panel)
	galleryAdd(app, &Widget{ID: "effects-transform-click", Parent: panel.ID, Kind: ButtonKind, Text: "Try this button", Variant: Secondary,
		Flex: &FlexStyle{Height: Px(32), NoShrink: true}, OnEvent: func(e Event) {
			if e.Type == Click {
				w := byID(app, e.ID)
				if w.Text == "Try this button" {
					w.Text = "It still works!"
				} else {
					w.Text = "Try this button"
				}
			}
		}})
	galleryAdd(app, &Widget{ID: "effects-transform-slider", Parent: panel.ID, Kind: SliderKind, Min: 0, Max: 100, Step: 1, Value: 40,
		Flex: &FlexStyle{Height: Px(20), NoShrink: true}})
	galleryAdd(app, &Widget{ID: "effects-tilt", Parent: "effects", Kind: ToggleKind, Text: "Tilt the panel", Icons: IconSlots{Leading: lucide.RotateCw},
		Flex: &FlexStyle{Height: Px(28), NoShrink: true}, OnEvent: func(e Event) {
			if e.Type == Change {
				if e.Value.(bool) {
					panel.Transform = &Transform{Rotation: -.055, ScaleX: .96, ScaleY: .96, OriginX: .5, OriginY: .5}
				} else {
					panel.Transform = &Transform{}
				}
			}
		}})
}
