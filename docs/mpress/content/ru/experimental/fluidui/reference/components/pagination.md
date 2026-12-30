---
title: "Пагинация"
description: "Пагинация позволяет пользователю просматривать длинный список постранично, переходя между пронумерованными страницами. Нумерация страниц начинается с единицы."
slug: "experimental/fluidui/reference/components/pagination"
sourcePath: "experimental/fluidui/reference/components/pagination.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pagination-dark.webp?theme=dark" alt="Ряд номеров страниц от 1 до 12, где страница 4 выделена рамкой как текущая, а ниже расположена строка «Страница 4 из 12»" width="704" height="147">
<img src="/assets/fluidui/reference/pagination-light.webp?theme=light" alt="Ряд номеров страниц от 1 до 12, где страница 4 выделена рамкой как текущая, а ниже расположена строка «Страница 4 из 12»" width="704" height="147">
</figure>

## Пример

Ниже приведён код, который создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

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

PaginationProps использует нумерацию страниц с единицы; нулевое значение Page выбирает первую страницу.

Чтобы просмотреть документацию этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPagination`, указав любое из приведённых выше имён.
