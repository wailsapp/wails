---
title: "Pagination"
description: "La pagination permet à l’utilisateur de parcourir une longue liste page par page, à l’aide de pages numérotées. La numérotation commence à un."
slug: "experimental/fluidui/reference/components/pagination"
sourcePath: "experimental/fluidui/reference/components/pagination.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pagination-dark.webp?theme=dark" alt="Une rangée de numéros de page de 1 à 12, la page 4 étant encadrée pour indiquer qu’il s’agit de la page actuelle, au-dessus d’une ligne affichant Page 4 sur 12" width="704" height="147">
<img src="/assets/fluidui/reference/pagination-light.webp?theme=light" alt="Une rangée de numéros de page de 1 à 12, la page 4 étant encadrée pour indiquer qu’il s’agit de la page actuelle, au-dessus d’une ligne affichant Page 4 sur 12" width="704" height="147">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

PaginationProps utilise des numéros de page commençant à un ; une valeur Page égale à zéro sélectionne la première page.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPagination` avec l’un des noms ci-dessus.
