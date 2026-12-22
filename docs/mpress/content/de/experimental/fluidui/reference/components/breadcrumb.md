---
title: "Breadcrumb-Navigation"
description: "Eine Breadcrumb-Navigation zeigt die Position des Benutzers innerhalb einer Hierarchie als Folge von Links an und ermöglicht die Navigation zurück zu übergeordneten Ebenen. Das mit „Current“ gekennzeichnete Element ist die aktuelle Seite."
slug: "experimental/fluidui/reference/components/breadcrumb"
sourcePath: "experimental/fluidui/reference/components/breadcrumb.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark" alt="Eine mit Pfeilspitzen getrennte Folge aus „Startseite“, „Komponenten“ und „Breadcrumb-Navigation“, bei der das letzte Element hervorgehoben ist; darunter eine Zeile mit der Aufforderung, auf ein Breadcrumb-Element zu klicken" width="411" height="114">
<img src="/assets/fluidui/reference/breadcrumb-light.webp?theme=light" alt="Eine mit Pfeilspitzen getrennte Folge aus „Startseite“, „Komponenten“ und „Breadcrumb-Navigation“, bei der das letzte Element hervorgehoben ist; darunter eine Zeile mit der Aufforderung, auf ein Breadcrumb-Element zu klicken" width="411" height="114">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func breadcrumbExample() fluidui.Element {
	status := fluidui.NewText("Click a crumb", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewBreadcrumb(fluidui.BreadcrumbProps{
			Items: []fluidui.BreadcrumbItem{
				{Value: "home", Text: "Home"},
				{Value: "components", Text: "Components"},
				{Value: "breadcrumb", Text: "Breadcrumb", Current: true},
			},
			OnNavigate: func(value string) { status.Widget.Text = "Go to " + value },
		}),
		status)
}
```

## API

### NewBreadcrumb

```go
func NewBreadcrumb(props BreadcrumbProps) Element
```

### BreadcrumbProps

```go
type BreadcrumbProps struct {
	Items      []BreadcrumbItem
	OnNavigate func(string)
}
```

### BreadcrumbItem

```go
type BreadcrumbItem struct {
	Value, Text string
	Current     bool
}
```

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBreadcrumb` mit einem der oben genannten Namen aus.
