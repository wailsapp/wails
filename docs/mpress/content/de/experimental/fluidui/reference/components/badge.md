---
title: "Badge"
description: "Ein Badge ist eine kleine, pillenförmige Kennzeichnung, die etwas mit einem oder zwei Wörtern bezeichnet, etwa einen Status oder eine Anzahl. Seine Variante bestimmt das Erscheinungsbild, sein Farbton kennzeichnet die Bedeutung farblich."
slug: "experimental/fluidui/reference/components/badge"
sourcePath: "experimental/fluidui/reference/components/badge.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/badge-dark.webp?theme=dark" alt="Eine Reihe mit vier Badges – Standard, Sekundär, Kontur und Destruktiv – über einer Reihe mit drei farblich abgestimmten Badges: Versendet in Grün, In Prüfung in Bernstein und Beta in Violett" width="485" height="134">
<img src="/assets/fluidui/reference/badge-light.webp?theme=light" alt="Eine Reihe mit vier Badges – Standard, Sekundär, Kontur und Destruktiv – über einer Reihe mit drei farblich abgestimmten Badges: Versendet in Grün, In Prüfung in Bernstein und Beta in Violett" width="485" height="134">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func badgeExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Default", fluidui.Default),
			fluidui.NewBadge("Secondary", fluidui.Secondary),
			fluidui.NewBadge("Outline", fluidui.Outline),
			fluidui.NewBadge("Destructive", fluidui.Destructive)),
		// A tone colours a badge by what it means, in light and dark themes alike.
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Shipped", fluidui.Secondary).Tone(fluidui.ToneSuccess),
			fluidui.NewBadge("In review", fluidui.Secondary).Tone(fluidui.ToneWarning),
			fluidui.NewBadge("Beta", fluidui.Secondary).Tone(fluidui.TonePurple)))
}
```

## API

### NewBadge

```go
func NewBadge(text string, variant Variant) Element
```

### Variant

```go
type Variant string
```

Variant legt das Erscheinungsbild eines Steuerelements fest. Der Nullwert entspricht Default.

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

### Tone

```go
type Tone string
```

Tone ist eine benannte Farbe für eine Komponente und unabhängig von deren Variant: ein Success-Badge, ein Warning-Hinweis, ein Purple-Umschalter oder Muted-Text. Jeder Farbton hat einen hellen und einen dunklen Wert, der aus dem aktiven Theme ausgewählt wird. Verwenden Sie Element.Color für eine eigene Farbe.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive ist die destruktive Farbe des Themes, die auch ein Destructive-Button verwendet – in jedem Skin jeweils hell und dunkel. Sie ist für einen Fehlerzustand vorgesehen, etwa für den StatusDot einer fehlgeschlagenen Aufgabe. Tones führt sie nicht auf, da Variant Destructive einem Steuerelement bereits dieses Erscheinungsbild verleiht.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted ist die dezentere Textfarbe des Themes – in jedem Skin jeweils hell und dunkel. Sie ist für Text und Typografie vorgesehen und bietet keinen Akzent für ein Steuerelement.

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

### Element.Tone

```go
func (e Element) Tone(t Tone) Element
```

Tone färbt ein Element mit einem benannten Akzent neu ein. Badge, Button, Toggle, ToggleGroup, Alert, Checkbox, Switch, Radio, Slider, Progress, Text und Typography berücksichtigen diesen Wert.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBadge` mit einem beliebigen der oben genannten Namen aus.
