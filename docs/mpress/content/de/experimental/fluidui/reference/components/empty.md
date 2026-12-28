---
title: "Leerer Zustand"
description: "Ein leerer Zustand füllt einen Bereich, der noch keine Inhalte enthält, und erklärt, was fehlt und was zu tun ist. Kombinieren Sie ihn mit einer Schaltfläche, die die erste Aktion startet."
slug: "experimental/fluidui/reference/components/empty"
sourcePath: "experimental/fluidui/reference/components/empty.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/empty-dark.webp?theme=dark" alt="Ein Ordnersymbol über dem Titel „Noch keine Projekte“, eine Beschreibungszeile und die Schaltfläche „Projekt erstellen“, zentriert" width="337" height="340">
<img src="/assets/fluidui/reference/empty-light.webp?theme=light" alt="Ein Ordnersymbol über dem Titel „Noch keine Projekte“, eine Beschreibungszeile und die Schaltfläche „Projekt erstellen“, zentriert" width="337" height="340">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func emptyExample() fluidui.Element {
	status := fluidui.NewText("", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewEmpty("No projects yet", fluidui.EmptyProps{Description: "Create a project to get started.", Icon: "folder"}),
		fluidui.NewButton("Create project", fluidui.ButtonProps{OnClick: func() { status.Widget.Text = "Creating a project…" }}),
		status)
}
```

## API

### NewEmpty

```go
func NewEmpty(title string, props EmptyProps) Element
```

### EmptyProps

```go
type EmptyProps struct{ Description, Icon string }
```

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewEmpty` mit einem der oben genannten Namen aus.
