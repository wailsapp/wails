---
title: "Textanimation, Partikel und Glas"
description: "Buchstabenweise Textanimationen, Wischeffekte, Filter, GPU-Partikelfelder und Flüssigglas in FluidUI"
slug: "experimental/fluidui/motion/text-and-effects"
sourcePath: "experimental/fluidui/motion/text-and-effects.md"
---

Diese Effekte werden auf der GPU ausgeführt. `wails3 shot` rendert mit reduzierter Bewegung, sodass animierter Text als gewöhnlicher Text erscheint; Glas wird weiterhin dargestellt. Glas ist eine undurchsichtige Oberfläche, wenn `GlassOptions.ReducedTransparency` gesetzt ist oder der Renderer keinen Hintergrund darstellen kann.

## Text

`TextMotion` bewegt die Buchstaben im eigenen Text eines Widgets nacheinander oder bewegt dessen Wörter oder Zeilen. Die GPU bewegt die zwischengespeicherten Glyphen. Dadurch bleiben sie scharf, verbundene Emojis und kombinierende Zeichen bleiben zusammen, und der Aufwand ist nicht höher als bei gewöhnlichem Text:

<!-- compile: text -->
```go
func text() fluidui.Element {
	return fluidui.Text("Motion, natively.").FontSize(40).Weight(700).WithMotion(&fluidui.MotionSpec{
		Animate: animations.NewProps(),
		Text: &fluidui.TextMotion{
			Split:      animations.SplitGraphemes,
			From:       animations.NewProps().WithOpacity(0).WithY(30).WithRotate(-8),
			To:         animations.NewProps(),
			Transition: animations.TweenTransition(.5, animations.EaseOut),
			Stagger:    .04,
		},
	})
}
```

@image{src="/assets/guides/motion/text.gif" alt="Text, der Buchstabe für Buchstabe eingeblendet wird" expand}

`animations.SplitWords` und `animations.SplitLines` bewegen größere Einheiten, `Reverse` beginnt am Ende und `UI.ReplayMotion` spielt die Animation erneut ab.

## Wischeffekte und Filter

Ein `MotionSpec` kann ein Element mit einem Wischeffekt einblenden und Unschärfe, Helligkeit, Sättigung, Kontrast, Graustufen und Sepia animieren. Diese Effekte gelten für das Widget und alle seine untergeordneten Elemente:

<!-- compile: wipe -->
```go
func wipe() fluidui.Element {
	reveal := func(progress float64) animations.Props {
		return animations.NewProps().WithWipe(animations.Wipe{Shape: animations.WipeCircle, OriginX: .5, OriginY: .5, Progress: progress})
	}
	return fluidui.FlexRow(
		tile("wiped", "Wipe").WithMotion(&fluidui.MotionSpec{
			Initial: reveal(0), Animate: reveal(1),
			Transition: animations.TweenTransition(.7, animations.EaseInOut),
		}),
		tile("filtered", "Filter").WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithBlur(10).WithSaturation(0),
			Animate:    animations.NewProps().WithBlur(0).WithSaturation(1),
			Transition: animations.TweenTransition(.9, animations.EaseOut),
		}),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/wipe.gif" alt="Ein animierter kreisförmiger Wischeffekt und Filter" expand}

`WipeRect` bewegt eine gerade Kante entlang `Angle`, `WipeCircle` wächst von einem Ursprung aus und `WipeClock` führt eine Kreisbewegung aus.

## Partikel

`Renderer.MotionField` zeichnet ein Partikelfeld: `helix`, `orbit`, `wave` oder `wails`, wobei das Logo wie eine Fahne im Wind erscheint. Zeichne es in einem benutzerdefinierten Element und verwende `OnFrame` für den Taktgeber, der bei reduzierter Bewegung und während das Element ausgeblendet ist anhält:

<!-- compile: particles -->
```go
func particles() fluidui.Element {
	var now float64
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.MotionField(b, fluidui.MotionField{Shape: "helix", Count: 1800, Time: now, Trails: true, Grid: true})
	}).WithHeight(fluidui.Px(320)).OnFrame(func(seconds float64) bool {
		now = seconds
		return true
	})
}
```

@image{src="/assets/guides/motion/particles.gif" alt="Eine rotierende Partikelhelix mit Spuren" expand}

`Time` wiederholt sich alle 20 Sekunden. `Spread` und `Twist` formen das Feld, `Rotation` und `Tilt` bewegen die Kamera, und `Count` beträgt bis zu 4,096 oder 16,384 für `wails`.

## Flüssigglas

`WithGlass` verwandelt jeden Container in eine Scheibe, die das dahinter Gezeichnete bricht. Untergeordnete Elemente bleiben darüber scharf:

<!-- compile: glass -->
```go
func glass() fluidui.Element {
	var now float64
	return fluidui.FlexRow(
		fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			r.MotionField(b, fluidui.MotionField{Shape: "wave", Count: 1200, Time: now, Grid: true})
		}).WithFlex(fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Top: fluidui.Px(0), Right: fluidui.Px(0), Bottom: fluidui.Px(0)}).
			OnFrame(func(seconds float64) bool {
				now = seconds
				return true
			}),
		fluidui.FlexColumn(fluidui.Text("Liquid glass").FontSize(20).Weight(700)).
			Width(fluidui.Px(260)).Height(fluidui.Px(120)).Padding(18).WithGlass(fluidui.GlassOptions{Radius: 22}),
	).Height(fluidui.Px(320)).Padding(32)
}
```

@image{src="/assets/guides/motion/glass.webp" alt="Eine Glasscheibe über einem bewegten Feld" expand}

`fluidui.GlassClear` ist die transparentere Variante; `Thickness`, `BevelRadius`, `Saturation` und `Tint` verändern das Material. `ReducedTransparency` zeichnet eine undurchsichtige Oberfläche; ein Renderer ohne Unterstützung für Hintergründe tut dies ebenfalls.

Weiter: [Animationen in Ansichten](/experimental/fluidui/motion/views/).
