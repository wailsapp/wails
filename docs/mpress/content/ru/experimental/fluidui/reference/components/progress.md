---
title: "Ход выполнения"
description: "Индикатор выполнения показывает степень выполнения задачи в виде значения от 0 до 1. По мере выполнения работы изменяйте его Widget.Value или привяжите это свойство к числу."
slug: "experimental/fluidui/reference/components/progress"
sourcePath: "experimental/fluidui/reference/components/progress.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/progress-dark.webp?theme=dark" alt="Два индикатора выполнения с подписями: «Загрузка фотографий: 60 процентов» — заполнен частично; «Резервное копирование завершено» — заполнен полностью" width="560" height="184">
<img src="/assets/fluidui/reference/progress-light.webp?theme=light" alt="Два индикатора выполнения с подписями: «Загрузка фотографий: 60 процентов» — заполнен частично; «Резервное копирование завершено» — заполнен полностью" width="560" height="184">
</figure>

## Пример

Этот код создаёт показанное выше изображение. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такое значение.

```go
func progressExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewText("Uploading photos, 60%", fluidui.TextProps{}),
		fluidui.NewProgress(0.6),
		fluidui.NewText("Backup complete", fluidui.TextProps{}),
		fluidui.NewProgress(1))
}
```

## API

### NewProgress

```go
func NewProgress(value float64) Element
```

NewProgress показывает степень выполнения задачи в виде значения от 0 (ничего не выполнено) до 1 (всё выполнено). По мере выполнения работы изменяйте Widget.Value или привяжите его с помощью BindNumber.

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewProgress`, указав любое из приведённых выше имён.
