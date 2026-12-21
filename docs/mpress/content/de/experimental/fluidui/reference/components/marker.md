---
title: "Markierung"
description: "Eine Markierung ist eine beschriftete Linie in einem Chat, die ihn unterteilt, beispielsweise als Tagesüberschrift oder als Kennzeichnung der Stelle, an der ungelesene Nachrichten beginnen."
slug: "experimental/fluidui/reference/components/marker"
sourcePath: "experimental/fluidui/reference/components/marker.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/marker-dark.webp?theme=dark" alt="Eine „Heute“-Markierung über einer Nachricht und darunter eine Markierung für ungelesene Nachrichten mit dem Hinweis, dass hier neue Aktivitäten beginnen" width="828" height="271">
<img src="/assets/fluidui/reference/marker-light.webp?theme=light" alt="Eine „Heute“-Markierung über einer Nachricht und darunter eine Markierung für ungelesene Nachrichten mit dem Hinweis, dass hier neue Aktivitäten beginnen" width="828" height="271">
</figure>

## Beispiel

Dies ist der Code, mit dem die obige Abbildung erstellt wurde. Er gibt ein `Element` zurück, das überall dort eingefügt werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func markerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewMarker("Today", fluidui.MarkerProps{}),
		fluidui.NewMessage("Let's pick this up tomorrow.", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}).ID("message"),
		fluidui.NewMarker("Unread messages", fluidui.MarkerProps{Unread: true, Description: "New activity starts here."}))
}
```

## API

### NewMarker

```go
func NewMarker(text string, props MarkerProps) Element
```

### MarkerProps

```go
type MarkerProps struct {
	Description string
	Unread      bool
}
```

Um diese API in einem Terminal zu lesen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarker` mit einem beliebigen der oben genannten Namen aus.
