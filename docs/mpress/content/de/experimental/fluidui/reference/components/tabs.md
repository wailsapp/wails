---
title: "Registerkarten"
description: "Registerkarten zeigen jeweils einen Bereich mit zusammengehörigen Inhalten an, der über eine Reihe von Beschriftungen ausgewählt wird. Mit den Pfeiltasten wechseln Sie zwischen den Registerkarten. Eine Registerkarte kann deaktiviert sein oder ein Symbol enthalten."
slug: "experimental/fluidui/reference/components/tabs"
sourcePath: "experimental/fluidui/reference/components/tabs.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tabs-dark.webp?theme=dark" alt="Eine Reihe aus drei Registerkarten: Konto, Passwort und die abgeblendete Registerkarte Abrechnung. Die Registerkarte Konto ist ausgewählt; darunter befindet sich die zugehörige Karte mit einem Feld für den Anzeigenamen." width="828" height="308">
<img src="/assets/fluidui/reference/tabs-light.webp?theme=light" alt="Eine Reihe aus drei Registerkarten: Konto, Passwort und die abgeblendete Registerkarte Abrechnung. Die Registerkarte Konto ist ausgewählt; darunter befindet sich die zugehörige Karte mit einem Feld für den Anzeigenamen." width="828" height="308">
</figure>

## Beispiel

Mit diesem Code wurde die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func tabsExample() fluidui.Element {
	return fluidui.NewTabs(fluidui.TabsProps{
		Value: "account",
		Items: []fluidui.TabItem{
			{Value: "account", Text: "Account", Children: []fluidui.Element{
				fluidui.NewCard(fluidui.CardProps{Title: "Account", Description: "Change how you appear to others."},
					fluidui.NewInput(fluidui.InputProps{Placeholder: "Display name"}))}},
			{Value: "password", Text: "Password", Children: []fluidui.Element{
				fluidui.NewText("Change your password here.", fluidui.TextProps{})}},
			{Value: "billing", Text: "Billing", Disabled: true},
		},
	})
}
```

## API

### NewTabs

```go
func NewTabs(props TabsProps) Element
```

NewTabs behält alle Bereiche bei, sodass Änderungen beim Wechseln zwischen Registerkarten erhalten bleiben. Ein leerer Value-Wert wählt die erste aktivierte Registerkarte aus. Ausgeblendete Bereiche werden weder beim Layout noch bei der Treffertestung berücksichtigt.

### TabsProps

```go
type TabsProps struct {
	Items          []TabItem
	Value          string
	Variant        Variant
	OnChange       func(string)
	Orientation    TabsOrientation
	ActivationMode TabsActivationMode
	// Toolbar sits in the tab strip after the tabs, as an IDE's tool windows have
	// theirs: buttons for what the tabs show.
	Toolbar []Element
}
```

### TabItem

```go
type TabItem struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the tab label.
	Icons    IconSlots
	Children []Element
}
```

### TabsOrientation

```go
type TabsOrientation string
```

```go
const (
	TabsHorizontal TabsOrientation = "horizontal"
	TabsVertical   TabsOrientation = "vertical"
)
```

### TabsActivationMode

```go
type TabsActivationMode string
```

```go
const (
	TabsAutomatic TabsActivationMode = "automatic"
	TabsManual    TabsActivationMode = "manual"
)
```

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTabs` mit einem der oben aufgeführten Namen aus.
