---
title: "Скелетон"
description: "Скелетон — это светло-серый блок, который временно занимает место ещё загружаемого содержимого, чтобы страница не смещалась после его появления."
slug: "experimental/fluidui/reference/components/skeleton"
sourcePath: "experimental/fluidui/reference/components/skeleton.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/skeleton-dark.webp?theme=dark" alt="Серый круг и две серые полосы разной длины рядом с ним — контур аватара с заголовком и подзаголовком" width="840" height="134">
<img src="/assets/fluidui/reference/skeleton-light.webp?theme=light" alt="Серый круг и две серые полосы разной длины рядом с ним — контур аватара с заголовком и подзаголовком" width="840" height="134">
</figure>

## Пример

Этот код отрисовал изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, принимающее такой элемент.

```go
func skeletonExample() fluidui.Element {
	// A skeleton holds the place of content that is still loading.
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSkeleton().ID("avatar").WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
			fluidui.NewSkeleton().WithWidth(fluidui.Px(260)).WithHeight(fluidui.Px(16)),
			fluidui.NewSkeleton().WithWidth(fluidui.Px(190)).WithHeight(fluidui.Px(16))))
}
```

## API

### NewSkeleton

```go
func NewSkeleton() Element
```

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSkeleton`, указав любое из приведённых выше имён.
