---
title: "Feld"
description: "Ein Feld gruppiert ein Steuerelement mit seiner Beschriftung, Beschreibung und Validierungsmeldung und kennzeichnet ein erforderliches Steuerelement ausdrücklich."
slug: "experimental/fluidui/reference/components/field"
sourcePath: "experimental/fluidui/reference/components/field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/field-dark.webp?theme=dark" alt="Drei Felder: E-Mail mit einem Sternchen für die Pflichtangabe, einem Eingabefeld und einer Beschreibung darunter; Benutzername mit einem rot umrandeten Eingabefeld und einer roten Meldung darunter; sowie Benachrichtigungen mit einem Schalter neben der Beschriftung" width="532" height="411">
<img src="/assets/fluidui/reference/field-light.webp?theme=light" alt="Drei Felder: E-Mail mit einem Sternchen für die Pflichtangabe, einem Eingabefeld und einer Beschreibung darunter; Benutzername mit einem rot umrandeten Eingabefeld und einer roten Meldung darunter; sowie Benachrichtigungen mit einem Schalter neben der Beschriftung" width="532" height="411">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo die Baumstruktur eines Fensters ein solches Element akzeptiert.

```go
func fieldExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(340)},
		fluidui.NewField(fluidui.FieldProps{
			Label:       "Email",
			Description: "We never share it.",
			Required:    true,
		}, fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email")),
		// Error shows the message and marks the control invalid.
		fluidui.NewField(fluidui.FieldProps{Label: "Username", Error: "Use at least three characters."},
			fluidui.NewInput(fluidui.InputProps{Value: "ab"})),
		fluidui.NewField(fluidui.FieldProps{Label: "Notifications", Horizontal: true},
			fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify")))
}
```

## API

### NewField

```go
func NewField(props FieldProps, control Element) Element
```

NewField versieht ein Steuerelement mit einer Beschriftung und platziert dessen Beschreibung und Validierungsmeldung darunter, wobei sie für Hilfstechnologien miteinander verknüpft werden. Durch Drücken der Beschriftung erhält das Steuerelement den Fokus. Ein nicht leerer Error-Wert kennzeichnet das Steuerelement als ungültig und zeigt die Meldung an. Required fügt der Beschriftung ein Sternchen hinzu und hält Platz für die Meldung frei, sodass sich das Layout nicht verschiebt, wenn eine Meldung erscheint. Horizontal platziert die Beschriftung neben dem Steuerelement.

### FieldProps

```go
type FieldProps struct {
	Label, Description, Error string
	Required, Horizontal      bool
}
```

FieldProps verknüpft eine sichtbare Beschriftung, eine Beschreibung und eine Validierungsmeldung mit einem Steuerelement. Required wird ausdrücklich angezeigt und nicht allein durch Farbe kenntlich gemacht.

### NewFieldError

```go
func NewFieldError(message string) Element
```

NewFieldError erstellt eine Validierungsmeldung in der destruktiven Farbe des Themes, die ausgeblendet bleibt, solange sie leer ist.

Um diese API in einem Terminal aufzurufen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewField` mit einem beliebigen der oben genannten Namen aus.
