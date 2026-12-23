---
title: "Hinweis"
description: "Ein Hinweis ist ein Banner auf der Seite, das den Leser mit einem Titel, einer Beschreibung und einem Symbol über etwas informiert. Die destruktive Variante ist für Fehler vorgesehen."
slug: "experimental/fluidui/reference/components/alert"
sourcePath: "experimental/fluidui/reference/components/alert.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dark.webp?theme=dark" alt="Zwei umrandete Banner: „Änderungen gespeichert“ mit einer Beschreibung und „Verbindung konnte nicht hergestellt werden“ im roten destruktiven Stil" width="828" height="296">
<img src="/assets/fluidui/reference/alert-light.webp?theme=light" alt="Zwei umrandete Banner: „Änderungen gespeichert“ mit einer Beschreibung und „Verbindung konnte nicht hergestellt werden“ im roten destruktiven Stil" width="828" height="296">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func alertExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewAlert("Changes saved", fluidui.AlertProps{Description: "Your profile is up to date.", Icon: "info"}),
		fluidui.NewAlert("Could not connect", fluidui.AlertProps{
			Description: "Check your network and try again.", Icon: "info", Variant: fluidui.Destructive}))
}
```

## API

### NewAlert

```go
func NewAlert(title string, props AlertProps) Element
```

### AlertProps

```go
type AlertProps struct {
	Description, Icon string
	Variant           Variant
}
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

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlert` mit einem beliebigen der oben genannten Namen aus.
