---
title: "Vorgaben, Einblendungen und Ausblendungen"
description: "Benannte Animationen, Einblendungen, Ausblendungen, Hover- und Drückzustände in FluidUI"
slug: "experimental/fluidui/motion/enter-and-exit"
sourcePath: "experimental/fluidui/motion/enter-and-exit.md"
---

Alle verwenden `MotionSpec`, das beschreibt, wie sich ein einzelnes Element bewegt. Es ändert die Darstellung; Layout, Treffertests und Barrierefreiheit bleiben dort, wo das Layout das Widget platziert hat. Jedes Beispiel hier ist eine Funktion, die ein Element zurückgibt. Sie können es in das `content` aus [der Einrichtung](/experimental/fluidui/motion/#the-windows-ui) einfügen.

## Vorgaben

Es gibt 97 benannte Animationen – den vollständigen Animate.css-Satz 4.1.1. Weise einem Element eine davon zu, damit sie beim Einblenden abgespielt wird:

<!-- compile: preset -->
```go
func preset() fluidui.Element {
	return tile("welcome", "Welcome").WithAnimationPreset("fadeInUp")
}
```

Übergeben Sie Optionen, um das Timing zu ändern:

<!-- compile: presettiming -->
```go
func presettiming() fluidui.Element {
	return tile("slow", "Slow").WithAnimationPreset("bounceIn", fluidui.AnimationPresetOptions{Duration: 1.5, Delay: .2})
}
```

Verwenden Sie `UI.Animate`, um eine Animation für etwas abzuspielen, das bereits auf dem Bildschirm angezeigt wird:

<!-- compile: animate -->
```go
func animate() fluidui.Element {
	return fluidui.FlexColumn(
		tile("target", "Press the button"),
		fluidui.Button("Shake").OnClick(func() {
			if spec, ok := fluidui.AnimationPreset("rubberBand"); ok {
				screen.Animate("target", spec)
			}
		}),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/preset.gif" alt="Eine Vorgabe, die auf einem Widget auf dem Bildschirm abgespielt wird" expand}

`fluidui.AnimationPresetNames()` listet alle Vorgaben für eine Auswahl auf. Ein Name, der keiner Vorgabe entspricht, führt bei `AddTree` zu einem Fehler. Eine Vorgabe, die etwas ausblendet, lässt es erwartungsgemäß ausgeblendet.

## Einblenden

Geben Sie für eine eigene Einblendung an, von welchem Zustand das Element ausgeht. Es wird bis zu der Position animiert, an der es vom Layout platziert wurde; ausgelassene Eigenschaften bleiben im Ruhezustand:

<!-- compile: enter -->
```go
func enter() fluidui.Element {
	return tile("card", "Hello").WithMotion(&fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(24),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.TweenTransition(.35, animations.EaseOut),
	})
}
```

`animations.SpringTransition(animations.SpringGentle())` verwendet eine Federanimation statt eines Tweens. `UI.ReplayMotion` spielt eine Einblendung erneut ab.

Eine Liste wird zeilenweise eingeblendet, indem jede nachfolgende Zeile etwas stärker verzögert wird:

<!-- compile: stagger -->
```go
func stagger() fluidui.Element {
	rows := fluidui.FlexColumn().Gap(8)
	for i, name := range []string{"One", "Two", "Three"} {
		rows = rows.WithChildren(fluidui.Text(name).ID("row-"+name).WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithOpacity(0).WithX(-16),
			Animate:    animations.NewProps().WithOpacity(1),
			Transition: animations.TweenTransition(.3, animations.EaseOut),
			Delay:      float64(i) * .06,
		}))
	}
	return rows
}
```

## Ausblenden

Ein Element kann nur über seine Ausblendung verschwinden, wenn etwas auf deren Abschluss wartet. Dafür gibt es zwei Möglichkeiten.

`UI.RemoveAnimated` spielt die Ausblendung ab und entfernt anschließend das Element. Es nimmt sofort keine Eingaben mehr an. Mit `WithLayoutGroup` auf dem übergeordneten Element gleiten die verbleibenden Elemente in die Lücke:

<!-- compile: remove -->
```go
func remove() fluidui.Element {
	chip := func(id string) fluidui.Element {
		return tile(id, id).WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithOpacity(0).WithY(24),
			Animate:    animations.NewProps().WithOpacity(1),
			Exit:       animations.NewProps().WithOpacity(0).WithScale(.6),
			Transition: animations.TweenTransition(.35, animations.EaseOut),
		})
	}
	return fluidui.FlexColumn(
		fluidui.FlexRow(chip("a"), chip("b")).ID("chips").Gap(8).
			WithLayoutGroup(fluidui.Transition{Duration: .25, Easing: fluidui.EaseInOut}),
		fluidui.Button("Remove").OnClick(func() { screen.RemoveAnimated("b") }),
		fluidui.Button("Add").OnClick(func() { screen.AddChildTree("chips", chip("c")) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/exit.gif" alt="Ein Chip verschwindet, und die anderen schließen die Lücke" expand}

`BindVisible` bewirkt dasselbe anhand einer Eigenschaft und behält das Element bei, sodass es durch seine Einblendung zurückkehren kann. Wenn Sie den Zustand während der Animation ändern, kehrt sie sich von der aktuellen Position aus um. Dies ist normalerweise das gewünschte Verhalten, da eine Aktion eine Eigenschaft von überall aus setzen kann:

<!-- compile: visible -->
```go
func visible() fluidui.Element {
	shown := fluidui.NewProperty(true)
	spec := (&fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithX(-60),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.SpringTransition(animations.SpringGentle()),
	}).ExitPreset("fadeOutDown", fluidui.AnimationPresetOptions{Duration: .4})
	return fluidui.FlexColumn(
		tile("panel", "Now you see me").WithMotion(spec).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/visible.gif" alt="Eine Kachel wird mit einer Vorgabe ausgeblendet und kehrt mit einer Federanimation zurück" expand}

`Exit` ist ein Satz von Eigenschaften, zu denen animiert wird, und `ExitPreset` benennt eine Vorgabe für die Ausblendung. Sofern Sie nicht `ExitTransition` festlegen, verwendet die Ausblendung `Transition` ohne dessen Verzögerung oder Wiederholung. Ein Element ohne Bewegung wird sofort ausgeblendet.

Sobald das Element verschwunden ist, belegt es keinen Platz mehr. Daher ändert sich das Layout am Ende der Ausblendung. Wenn dieser Sprung sichtbar wäre, setzen Sie `WithLayoutGroup` auf das übergeordnete Element oder verwenden Sie einen [Komponentenübergang](/experimental/fluidui/motion/transitions/), der den Platz des Elements beibehält.

## Hover- und Drückzustände

`WhileHover`, `WhileTap`, `WhileFocus` und `WhileDrag` werden während ihrer Anwendung über `Animate` gelegt. Bei einer Unterbrechung beginnt die neue Animation mit dem aktuell dargestellten Zustand. Sie funktionieren mit allem, auch mit einem einfachen Container. Wenn der Mauszeiger über einem Steuerelement innerhalb einer Karte liegt, gilt dies auch als Hover-Zustand der Karte:

<!-- compile: hover -->
```go
func hover() fluidui.Element {
	return tile("press", "Hover or press").WithMotion(&fluidui.MotionSpec{
		Animate:    animations.NewProps().WithScale(1),
		WhileHover: animations.NewProps().WithScale(1.08),
		WhileTap:   animations.NewProps().WithScale(.94),
		Transition: animations.TweenTransition(.14, animations.EaseOut),
	})
}
```

`WhileInView` gilt, während das Widget in den sichtbaren Bereich gescrollt ist, und `InViewThreshold` legt fest, wie viel davon dafür sichtbar sein muss.

## Benannte Varianten

Varianten sind benannte Eigenschaftssätze. Binden Sie eine Variante an eine Eigenschaft; das Element wird dann von seiner jeweiligen Position aus zu ihr animiert:

<!-- compile: variants -->
```go
func variants() fluidui.Element {
	mood := fluidui.NewProperty("")
	return fluidui.FlexColumn(
		tile("mood", "Mood").WithMotion(&fluidui.MotionSpec{
			Animate: animations.NewProps(),
			Variants: animations.Variants{
				"lifted": animations.NewProps().WithY(-8).WithScale(1.04),
				"faded":  animations.NewProps().WithOpacity(.4),
			},
			Transition: animations.TweenTransition(.25, animations.EaseOut),
		}).BindMotionVariant(mood),
		fluidui.Button("Lift").OnClick(func() { mood.Set("lifted") }),
		fluidui.Button("Fade").OnClick(func() { mood.Set("faded") }),
		fluidui.Button("Reset").OnClick(func() { mood.Set("") }),
	).Gap(8)
}
```

`UI.StaggerMotionVariants` ändert mehrere nacheinander.

## Ziehen

`Drag` folgt dem Zeiger, und `SnapBack` kehrt beim Loslassen zurück. Der Versatz bleibt innerhalb von `Constraints`; mit `Elastic` kann er über diese Grenzen hinaus gedehnt werden:

<!-- compile: drag -->
```go
func drag() fluidui.Element {
	return tile("handle", "Drag me").WithMotion(&fluidui.MotionSpec{
		Animate:   animations.NewProps(),
		WhileDrag: animations.NewProps().WithScale(1.04),
		Drag: &fluidui.DragMotion{
			SnapBack: true, Elastic: .3,
			Constraints: &fluidui.DragConstraints{Left: -80, Right: 80, Top: -30, Bottom: 30},
			Transition:  animations.SpringTransition(animations.SpringGentle()),
		},
	})
}
```

## Zeitleisten

Um mehrere Abläufe selbst zu choreografieren, platziert `animations.Timeline` Tweens an Zeitpunkten und Marken und bietet Wiedergabe, Pause, Suche und Rückwärtswiedergabe. Es verarbeitet Werte und ruft Ihre Callbacks auf, sodass es beliebige Abläufe steuern kann. Treiben Sie es über `OnFrame` voran:

<!-- compile: timeline -->
```go
func timeline() fluidui.Element {
	var x float64
	line := animations.NewTimeline()
	line.FromTo(0, func(p animations.Props) { x = p.Resolved().X },
		animations.NewProps().WithX(0), animations.NewProps().WithX(200),
		animations.TweenVars{Duration: 1.5, Ease: animations.CubicOut})
	line.Play()
	last := 0.0
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(fluidui.Rect{X: b.X + x, Y: b.Y, W: 40, H: 40}, 8, r.Theme.Primary)
	}).WithHeight(fluidui.Px(40)).OnFrame(func(seconds float64) bool {
		step := min(seconds-last, .05) // (it does not run while hidden, so this can be a long time)
		last = seconds
		return line.Advance(step)
	})
}
```

## Steuerelemente und Layout

Steuerelemente sind bereits animiert. Das von einem Fenster aktivierte `MotionTheme` des Skins deckt Hover- und Drückzustände, die Auswahl in Tabs und Schaltern, Pop-ups sowie das Layout ab. `UI.Motion` ersetzt es, und `fluidui.DefaultMotion()` dient als Ausgangspunkt. `WithLayoutGroup` animiert Layoutänderungen in einem Teilbaum, und `WithPresence` steuert das Timing beim Öffnen und Schließen eines einzelnen Overlays.

Der Skin ändert das Erscheinungsbild und die Geschwindigkeit dieser Animationen, nicht ihre Verwendung.

Weiter: [Übergänge und Shader](/experimental/fluidui/motion/transitions/).
