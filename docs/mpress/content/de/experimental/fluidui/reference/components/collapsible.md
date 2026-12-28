---
title: "Einklappbarer Bereich"
description: "Ein einklappbarer Bereich blendet einen Inhaltsbereich ein oder aus, wenn sein Auslöser betätigt wird. Der Inhalt behält im ausgeblendeten Zustand seinen Status, beispielsweise eingegebenen Text."
slug: "experimental/fluidui/reference/components/collapsible"
sourcePath: "experimental/fluidui/reference/components/collapsible.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/collapsible-dark.webp?theme=dark" alt="Eine umrandete Schaltfläche mit der Beschriftung „Geänderte Dateien anzeigen“ und einem Aufklappsymbol, darunter eine geöffnete Liste mit drei Dateinamen" width="308" height="214">
<img src="/assets/fluidui/reference/collapsible-light.webp?theme=light" alt="Eine umrandete Schaltfläche mit der Beschriftung „Geänderte Dateien anzeigen“ und einem Aufklappsymbol, darunter eine geöffnete Liste mit drei Dateinamen" width="308" height="214">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das du überall dort einsetzen kannst, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func collapsibleExample() fluidui.Element {
	return fluidui.NewCollapsible(fluidui.CollapsibleProps{Open: true},
		fluidui.NewButton("Show changed files", fluidui.ButtonProps{
			Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.ChevronsUpDown}, Trigger: "repo-files",
		}).WithFlex(fluidui.FlexStyle{AlignSelf: fluidui.AlignStart}),
		// The content keeps its state while it is closed.
		fluidui.NewCollapsibleContent(
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Padding: fluidui.AllEdges(8)},
				fluidui.NewText("README.md", fluidui.TextProps{}),
				fluidui.NewText("docs/install.md", fluidui.TextProps{}),
				fluidui.NewText("cmd/server/main.go", fluidui.TextProps{})))).ID("repo-files")
}
```

## API

### NewCollapsible

```go
func NewCollapsible(props CollapsibleProps, children ...Element) Element
```

### NewCollapsibleContent

```go
func NewCollapsibleContent(children ...Element) Element
```

### CollapsibleProps

```go
type CollapsibleProps struct {
	Open         bool
	OnOpenChange func(bool)
}
```

Um diese API in einem Terminal anzuzeigen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCollapsible` mit einem der obigen Namen aus.
