---
title: "Kontrollkästchen"
description: "Ein Kontrollkästchen stellt eine Ein- oder Aus-Auswahl dar. Es kann auch einen unbestimmten Zustand annehmen, wenn bei einem übergeordneten Element nur ein Teil seiner untergeordneten Elemente ausgewählt ist."
slug: "experimental/fluidui/reference/components/checkbox"
sourcePath: "experimental/fluidui/reference/components/checkbox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/checkbox-dark.webp?theme=dark" alt="Drei beschriftete Kontrollkästchen: „Allgemeine Geschäftsbedingungen akzeptieren“ ist nicht aktiviert, „Produktneuigkeiten senden“ ist aktiviert und „Alle auswählen“ zeigt als unbestimmten Zustand einen Strich; darunter befindet sich eine abgeblendete Schaltfläche „Weiter“" width="371" height="240">
<img src="/assets/fluidui/reference/checkbox-light.webp?theme=light" alt="Drei beschriftete Kontrollkästchen: „Allgemeine Geschäftsbedingungen akzeptieren“ ist nicht aktiviert, „Produktneuigkeiten senden“ ist aktiviert und „Alle auswählen“ zeigt als unbestimmten Zustand einen Strich; darunter befindet sich eine abgeblendete Schaltfläche „Weiter“" width="371" height="240">
</figure>

## Beispiel

Dieser Code hat die Abbildung oben erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func checkboxExample() fluidui.Element {
	next := fluidui.NewButton("Continue", fluidui.ButtonProps{Disabled: true})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{
				OnChange: func(accepted bool) { next.Widget.Disabled = !accepted },
			}).ID("terms"),
			fluidui.NewLabel("Accept the terms and conditions").For("terms")),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: true}).ID("news"),
			fluidui.NewLabel("Send me product news").For("news")),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{Indeterminate: true}).ID("some"),
			fluidui.NewLabel("Select all (some chosen)").For("some")),
		next)
}
```

## API

### NewCheckbox

```go
func NewCheckbox(props CheckboxProps) Element
```

### CheckboxProps

```go
type CheckboxProps struct {
	Checked, Disabled, Invalid bool
	// Indeterminate displays a mixed selection. Activation checks the checkbox
	// and clears this state. Ignored by switches.
	Indeterminate bool
	OnChange      func(bool)
}
```

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCheckbox` mit einem beliebigen der oben genannten Namen aus.
