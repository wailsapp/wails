---
title: "Optionsfeldgruppe"
description: "Eine Optionsfeldgruppe bietet mehrere Optionen, von denen genau eine ausgewählt wird. Mit den Pfeiltasten wechseln Sie zwischen ihnen; einzelne Optionen können deaktiviert werden."
slug: "experimental/fluidui/reference/components/radio-group"
sourcePath: "experimental/fluidui/reference/components/radio-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/radio-group-dark.webp?theme=dark" alt="Vier Optionsfelder – Starter (ausgewählt), Pro, Team und ein abgeblendetes Enterprise – über der Zeile „Plan: Starter“" width="178" height="262">
<img src="/assets/fluidui/reference/radio-group-light.webp?theme=light" alt="Vier Optionsfelder – Starter (ausgewählt), Pro, Team und ein abgeblendetes Enterprise – über der Zeile „Plan: Starter“" width="178" height="262">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func radioGroupExample() fluidui.Element {
	status := fluidui.NewText("Plan: Starter", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewRadioGroup(fluidui.RadioGroupProps{
			Value: "starter",
			Options: []fluidui.Choice{
				{Value: "starter", Text: "Starter"},
				{Value: "pro", Text: "Pro"},
				{Value: "team", Text: "Team"},
				{Value: "enterprise", Text: "Enterprise", Disabled: true},
			},
			OnChange: func(plan string) { status.Widget.Text = "Plan: " + plan },
		}).ID("plan"),
		status)
}
```

## API

### NewRadioGroup

```go
func NewRadioGroup(props RadioGroupProps) Element
```

NewRadioGroup versieht jede Option mit einem Optionsfeld und einer lesbaren Beschriftung. Gruppenstatus und Tastaturnavigation verwenden das vorhandene Interaktionsmodell für Optionsfelder.

### RadioGroupProps

```go
type RadioGroupProps struct {
	Options  []Choice
	Value    string
	Disabled bool
	OnChange func(string)
}
```

### Choice

```go
type Choice struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the label where the component draws them
	// (toggle groups); other components ignore it.
	Icons IconSlots
}
```

Choice beschreibt einen Wert in einer zustandsbehafteten Auswahlgruppe.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRadioGroup` mit einem beliebigen der oben genannten Namen aus.
