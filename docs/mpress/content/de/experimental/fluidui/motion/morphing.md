---
title: "Morphing zwischen Zuständen"
description: "Größe, Farbe und Form einer FluidUI-Komponente ändern, Steuerelemente zwischen übergeordneten Elementen verschieben und Steuerelemente in andere Steuerelemente umwandeln"
slug: "experimental/fluidui/motion/morphing"
sourcePath: "experimental/fluidui/motion/morphing.md"
---

Ein Morph verändert die Komponente selbst. Layout, Radius, Farben, Rahmen, Schatten und Deckkraft ändern sich gemeinsam, die Umgebung folgt der Änderung, und die Komponente bleibt während des gesamten Vorgangs aktiv: Ein Feld behält seinen Text und seine Einfügemarke, und eine Schaltfläche funktioniert auch während der Bewegung. Nach einer Unterbrechung wird der Vorgang ausgehend vom aktuellen Bildschirminhalt fortgesetzt.

## Morph-Zustände

Benenne die Darstellungen einer Komponente und binde die anzuzeigende Darstellung. Ein Zustand beschreibt, was von der ursprünglich erstellten Komponente abweicht; `nil` entspricht daher dieser Darstellung:

<!-- compile: states -->
```go
func states() fluidui.Element {
	look := fluidui.NewProperty("small")
	return fluidui.FlexColumn(
		tile("morphing", "Morph me").WithMorphStates(fluidui.MorphStates{
			Initial: "small",
			Timing:  fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut},
			States: map[string]func(*fluidui.ComponentMorph){
				"small": nil,
				"large": func(m *fluidui.ComponentMorph) {
					part := m.Part("morphing")
					part.Flex.Width, part.Flex.Height = fluidui.Px(400), fluidui.Px(150)
					part.Surface.Radius = 48
					part.Surface.Shadows = fluidui.Elevation(3)
				},
			},
		}).BindMorphState(look),
		fluidui.Button("Large").ID("grow").OnClick(func() { look.Set("large") }),
		fluidui.Button("Small").ID("shrink").OnClick(func() { look.Set("small") }),
	).ID("states-page").Gap(12)
}
```

@image{src="/assets/guides/motion/morph.gif" alt="Eine Kachel, die durch Morphing größer wird und Radius sowie Farbe ändert" expand}

`Part` gibt den Eintrag eines Widgets in der Momentaufnahme zurück – für das Wurzelelement oder ein beliebiges darin enthaltenes Element. Bei einem Widget ohne Flex-Stil ist `Flex` nil, bei einem Widget ohne Oberfläche `Surface`. Weise einem Widget daher `WithSurface` zu, wenn ein Zustand seine Farbe ändert. `UI.MorphToState` bewirkt dasselbe im Code, und `OnChange` reagiert auf jede Änderung.

## Einmaliges Morphing

Für eine Änderung, die du erst zu diesem Zeitpunkt bestimmst, erstellst du eine Momentaufnahme der Komponente, bearbeitest die Kopie und führst das Morphing zu ihr aus. Die Momentaufnahme enthält Kopien, sodass sich nichts bewegt, bevor du es anforderst:

<!-- compile: once -->
```go
func once() fluidui.Element {
	return fluidui.FlexColumn(
		tile("resize", "Wider"),
		fluidui.Button("Widen").ID("wider").OnClick(func() {
			target, err := screen.CaptureComponentMorph("resize")
			if err != nil {
				return
			}
			target.Part("resize").Flex.Width = fluidui.Px(360)
			screen.MorphComponent("resize", target, fluidui.Transition{Duration: .4, Easing: fluidui.EaseInOut})
		}),
	).ID("once-page").Gap(12)
}
```

`UI.ValidateComponentMorph` prüft eine gespeicherte Momentaufnahme, etwa eine aus einer Datei geladene, ohne etwas zu ändern.

## Gemeinsam verwendete Elemente

Setze `Parent` für einen Teil, um ein Steuerelement in einen anderen Container zu verschieben. Es bleibt dasselbe Steuerelement – einschließlich Wert, Fokus, Callbacks und Verlauf – und bewegt sich auf dem Weg über den anderen Panels. Es wird nichts kopiert, sodass du während der Bewegung Text in ein Feld eingeben kannst. Das erfasste Wurzelelement muss beide Container enthalten:

<!-- compile: shared -->
```go
func shared() fluidui.Element {
	panel := func(id string, children ...fluidui.Element) fluidui.Element {
		return fluidui.FlexColumn(children...).ID(id).Width(fluidui.Px(240)).Height(fluidui.Px(120)).Padding(12).Gap(8)
	}
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			panel("left", fluidui.Input().ID("traveller").Placeholder("Type, then move me")),
			panel("right", fluidui.Text("Inspector").ID("right-title").Muted()),
		).ID("shared-root").Gap(12),
		fluidui.Button("Move across").ID("move").OnClick(func() {
			target, err := screen.CaptureComponentMorph("shared-root")
			if err != nil {
				return
			}
			target.Part("traveller").Parent = "right"
			screen.MorphComponent("shared-root", target, fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut})
		}),
	).ID("shared-page").Gap(12)
}
```

@image{src="/assets/guides/motion/shared.gif" alt="Ein Feld, das von einem Panel zu einem anderen fliegt" expand}

## Strukturelle Morphs

`MorphStructure` ändert, welche Steuerelemente vorhanden sind. Übergib den Zielbaum und gib an, welche Steuerelemente in welche anderen übergehen. `Transfer` legt fest, was mit ihren Werten geschieht, denn nur du weißt, ob die Werte zweier Schieberegler gemittelt oder addiert werden sollen:

<!-- compile: structural -->
```go
func structural() fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.FlexColumn(
			fluidui.Slider().ID("channel-left").Position(20).Fluid(),
			fluidui.Slider().ID("channel-right").Position(80).Fluid(),
		).ID("channels").Gap(12).Width(fluidui.Px(360)),
		fluidui.Button("Combine").ID("combine").OnClick(func() {
			link := fluidui.MorphLink{
				From: []string{"channel-left", "channel-right"}, To: []string{"master"},
				Transfer: func(from, to []fluidui.MorphValue) error {
					to[0].Value = (from[0].Value + from[1].Value) / 2
					return nil
				},
			}
			screen.MorphStructure("channels", fluidui.StructuralMorph{
				Tree:  fluidui.FlexColumn(fluidui.Slider().ID("master").Fluid()).ID("channels").Width(fluidui.Px(360)),
				Links: []fluidui.MorphLink{link},
			}, fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut})
		}),
	).ID("structural-page").Gap(12)
}
```

@image{src="/assets/guides/motion/structural.gif" alt="Zwei Schieberegler, die zu einem zusammengeführt werden" expand}

Die gesamte Änderung wird geprüft, bevor sich etwas bewegt; bei einem Fehler bleibt das Original unverändert. `Retain` hält eine Komponente während der Änderung aktiv. Füge im neuen Baum einen Platzhalter mit ihrer ID ein. `UI.RegisterStructuralStates` und `UI.MorphStructuralState` benennen diese ebenfalls, ebenso wie `MorphStates` Darstellungen benennt.

## Was sollte ich verwenden?

| Du änderst | Verwende |
| --- | --- |
| Die Darstellung einer Komponente zwischen bekannten Darstellungen | `WithMorphStates` |
| Die zur Laufzeit bestimmte Darstellung | `CaptureComponentMorph` und `MorphComponent` |
| Die Position eines Steuerelements | `Part(id).Parent` |
| Die vorhandenen Steuerelemente | `MorphStructure` |

Bei reduzierter Bewegung wechselt jede dieser Änderungen direkt in ihren Endzustand.

Weiter: [Zwischen Bildschirmen wechseln](/experimental/fluidui/motion/scenes/).
