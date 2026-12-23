---
title: "Seitennavigation"
description: "Mit der Seitennavigation können Benutzer eine lange Liste seitenweise anhand nummerierter Seiten durchgehen. Die Seitennummerierung beginnt bei eins."
slug: "experimental/fluidui/reference/components/pagination"
sourcePath: "experimental/fluidui/reference/components/pagination.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pagination-dark.webp?theme=dark" alt="Eine Reihe von Seitennummern von 1 bis 12, wobei Seite 4 als aktuelle Seite umrandet ist, über einer Zeile mit dem Text „Seite 4 von 12“" width="704" height="147">
<img src="/assets/fluidui/reference/pagination-light.webp?theme=light" alt="Eine Reihe von Seitennummern von 1 bis 12, wobei Seite 4 als aktuelle Seite umrandet ist, über einer Zeile mit dem Text „Seite 4 von 12“" width="704" height="147">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func paginationExample() fluidui.Element {
	status := fluidui.NewText("Page 4 of 12", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewPagination(fluidui.PaginationProps{
			Pages: 12,
			Page:  4,
			OnChange: func(page int) {
				status.Widget.Text = fmt.Sprintf("Page %d of 12", page)
			},
		}),
		status)
}
```

## API

### NewPagination

```go
func NewPagination(props PaginationProps) Element
```

### PaginationProps

```go
type PaginationProps struct {
	Pages, Page int
	OnChange    func(int)
}
```

PaginationProps verwendet Seitennummern ab eins; für Page gleich null wird Seite eins ausgewählt.

Um diese API in einem Terminal anzuzeigen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPagination` mit einem der oben genannten Namen aus.
