---
title: "Индикатор загрузки"
description: "Индикатор загрузки — это вращающаяся дуга, которая показывает, что выполняется операция, когда невозможно определить степень её завершения. Если ход выполнения известен, используйте индикатор прогресса."
slug: "experimental/fluidui/reference/components/spinner"
sourcePath: "experimental/fluidui/reference/components/spinner.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/spinner-dark.webp?theme=dark" alt="Небольшой индикатор загрузки рядом с текстом «Синхронизация библиотеки»" width="289" height="84">
<img src="/assets/fluidui/reference/spinner-light.webp?theme=light" alt="Небольшой индикатор загрузки рядом с текстом «Синхронизация библиотеки»" width="289" height="84">
</figure>

## Пример

Этот код создал показанное выше изображение. Он возвращает `Element`, который можно разместить в любом месте дерева окна, где принимается такой элемент.

```go
func spinnerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSpinner().WithWidth(fluidui.Px(24)).WithHeight(fluidui.Px(24)),
		fluidui.NewText("Syncing your library…", fluidui.TextProps{}))
}
```

## API

### NewSpinner

```go
func NewSpinner() Element
```

Чтобы просмотреть этот API в терминале, выполните команду `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSpinner`, указав любое из приведённых выше имён.
