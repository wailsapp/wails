---
title: "Schaltflächengruppe"
description: "Eine Schaltflächengruppe verbindet zusammengehörige Schaltflächen zu einem segmentierten Steuerelement, optional mit Trennlinien und Textbeschriftungen dazwischen."
slug: "experimental/fluidui/reference/components/button-group"
sourcePath: "experimental/fluidui/reference/components/button-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/button-group-dark.webp?theme=dark" alt="Eine verbundene Reihe aus drei sekundären Schaltflächen „Liste“, „Raster“ und „Board“ mit dünnen Trennlinien, eine zweite verbundene Gruppe mit der Beschriftung „Zoom“ und zwei reinen Symbolschaltflächen sowie eine Zeile mit dem Text „Layout auswählen“" width="322" height="214">
<img src="/assets/fluidui/reference/button-group-light.webp?theme=light" alt="Eine verbundene Reihe aus drei sekundären Schaltflächen „Liste“, „Raster“ und „Board“ mit dünnen Trennlinien, eine zweite verbundene Gruppe mit der Beschriftung „Zoom“ und zwei reinen Symbolschaltflächen sowie eine Zeile mit dem Text „Layout auswählen“" width="322" height="214">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo die Baumstruktur eines Fensters ein solches Element akzeptiert.

```go
func buttonGroupExample() fluidui.Element {
	status := fluidui.NewText("Choose a layout", fluidui.TextProps{})
	pick := func(name string) func() { return func() { status.Widget.Text = name + " layout" } }
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButton("List", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("List")}),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Grid", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Grid")}).ID("grid"),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Board", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Board")})),
		// A group can also hold plain text, and stack its buttons.
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButtonGroupText("Zoom"),
			fluidui.NewButton("Zoom out", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Minus}, IconOnly: true}),
			fluidui.NewButton("Zoom in", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true})).ID("zoom"),
		status)
}
```

## API

### NewButtonGroup

```go
func NewButtonGroup(options ButtonGroupOptions, children ...Element) Element
```

NewButtonGroup verbindet zusammengehörige Schaltflächen zu einem Steuerelement: Die untergeordneten Elemente teilen sich ihre Rahmen, und nur die äußeren Ecken der Gruppe sind abgerundet. Jede Schaltfläche bleibt ein eigener Tabstopp mit eigenen Ereignissen. Untergeordnete Elemente können Schaltflächen, Umschalter, mit NewButtonGroupText erstellte Beschriftungen und mit NewButtonGroupSeparator erstellte Trennlinien sein. Eine verschachtelte Gruppe behält ihre eigenen Verbindungen bei. Vertical ordnet sie vertikal an.

### ButtonGroupOptions

```go
type ButtonGroupOptions struct {
	Vertical bool
}
```

ButtonGroupOptions verbindet die Ecken und Rahmen der direkten untergeordneten Elemente. Verschachtelte Gruppen werden durch acht Pixel Abstand getrennt und behalten ihre eigenen verbundenen untergeordneten Elemente bei. Schaltflächen bleiben einzelne Tabstopps mit gewöhnlichen Klick- und Tastaturereignissen.

### NewButtonGroupSeparator

```go
func NewButtonGroupSeparator(options ButtonGroupSeparatorOptions) Element
```

NewButtonGroupSeparator ist eine dünne Trennlinie zwischen den Schaltflächen einer Gruppe. Sie ist für Schaltflächen vorgesehen, deren Variante keinen eigenen Rahmen besitzt, der sie voneinander trennt.

### ButtonGroupSeparatorOptions

```go
type ButtonGroupSeparatorOptions struct {
	Horizontal bool
}
```

ButtonGroupSeparatorOptions verwendet standardmäßig eine vertikale Trennlinie, unabhängig von der Ausrichtung der zugehörigen Gruppe. Legen Sie Horizontal fest, um in einer vertikalen Gruppe eine horizontale Trennlinie zu verwenden.

### NewButtonGroupText

```go
func NewButtonGroupText(text string) Element
```

NewButtonGroupText ist eine Beschriftung innerhalb einer Schaltflächengruppe, beispielsweise eine Einheit oder eine Beschriftung für die daneben angeordneten Schaltflächen.

Um diese API in einem Terminal nachzulesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButtonGroup` mit einem beliebigen der oben genannten Namen aus.
