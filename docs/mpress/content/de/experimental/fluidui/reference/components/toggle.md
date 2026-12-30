---
title: "Umschalter"
description: "Ein Umschalter ist eine Schaltfläche, die gedrückt bleibt, bis sie erneut gedrückt wird. Er eignet sich für Ein-/Aus-Optionen wie Fettschrift und meldet jede Änderung."
slug: "experimental/fluidui/reference/components/toggle"
sourcePath: "experimental/fluidui/reference/components/toggle.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toggle-dark.webp?theme=dark" alt="Drei umrandete Umschalter in einer Reihe: Fett, Kursiv (gedrückt) und ein Umschalter nur mit Unterstreichungssymbol; darunter eine Zeile mit dem Text „Fett ist aus“" width="368" height="137">
<img src="/assets/fluidui/reference/toggle-light.webp?theme=light" alt="Drei umrandete Umschalter in einer Reihe: Fett, Kursiv (gedrückt) und ein Umschalter nur mit Unterstreichungssymbol; darunter eine Zeile mit dem Text „Fett ist aus“" width="368" height="137">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func toggleExample() fluidui.Element {
	status := fluidui.NewText("Bold is off", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
			fluidui.NewToggle("Bold", fluidui.ToggleProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: lucide.Bold},
				OnChange: func(on bool) {
					if on {
						status.Widget.Text = "Bold is on"
					} else {
						status.Widget.Text = "Bold is off"
					}
				},
			}),
			fluidui.NewToggle("Italic", fluidui.ToggleProps{Variant: fluidui.Outline, Pressed: true, Icons: fluidui.IconSlots{Leading: lucide.Italic}}),
			fluidui.NewToggle("Underline", fluidui.ToggleProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Underline}, IconOnly: true})),
		status)
}
```

## API

### NewToggle

```go
func NewToggle(text string, props ToggleProps) Element
```

### ToggleProps

```go
type ToggleProps struct {
	Pressed, Disabled bool
	Variant           Variant
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square toggle. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly bool
	OnChange func(bool)
}
```

### Variant

```go
type Variant string
```

Variant bestimmt das Erscheinungsbild eines Steuerelements. Der Nullwert entspricht Default.

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

### IconSlots

```go
type IconSlots struct {
	Leading, Trailing lucide.Icon
	Options           IconOptions
	// contains filtered or unexported fields
}
```

IconSlots fügt Lucide-Symbole vor und nach dem Text einer Komponente ein. Dies ist die bevorzugte Methode, ein Symbol in eine Komponente einzufügen: Die Symbole sind typisierte lucide.Icon-Werte, die beim Kompilieren des Codes geprüft werden. Element.Icon(name) bewirkt dasselbe anhand eines Namens als Zeichenfolge, und NewIcon erstellt ein eigenständiges Symbol. Die Komponente legt Größe, Abstände, Zustandsfarben und Deckkraft im deaktivierten Zustand fest. Für ein Steuerelement, das nur sein Symbol anzeigt, setzen Sie IconOnly in ButtonProps oder ToggleProps. Options überschreibt die Farbe oder Strichdarstellung der Symbole, nicht das Erscheinungsbild der Beschriftung. Typisierte Symbole erfordern wie Renderer.DrawIcon das GPU IconBackend.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToggle` mit einem beliebigen der oben genannten Namen aus.
