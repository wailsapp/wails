---
title: "Бейдж"
description: "Бейдж — это небольшая плашка в форме капсулы, которая помечает что-либо одним-двумя словами, например указывает состояние или количество. Вариант определяет её внешний вид, а тон задаёт цвет в соответствии со смыслом."
slug: "experimental/fluidui/reference/components/badge"
sourcePath: "experimental/fluidui/reference/components/badge.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/badge-dark.webp?theme=dark" alt="Ряд из четырёх бейджей — Default, Secondary, Outline и Destructive — над рядом из трёх бейджей с заданным тоном: зелёный Shipped, янтарный In review и фиолетовый Beta" width="485" height="134">
<img src="/assets/fluidui/reference/badge-light.webp?theme=light" alt="Ряд из четырёх бейджей — Default, Secondary, Outline и Destructive — над рядом из трёх бейджей с заданным тоном: зелёный Shipped, янтарный In review и фиолетовый Beta" width="485" height="134">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой элемент.

```go
func badgeExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Default", fluidui.Default),
			fluidui.NewBadge("Secondary", fluidui.Secondary),
			fluidui.NewBadge("Outline", fluidui.Outline),
			fluidui.NewBadge("Destructive", fluidui.Destructive)),
		// A tone colours a badge by what it means, in light and dark themes alike.
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Shipped", fluidui.Secondary).Tone(fluidui.ToneSuccess),
			fluidui.NewBadge("In review", fluidui.Secondary).Tone(fluidui.ToneWarning),
			fluidui.NewBadge("Beta", fluidui.Secondary).Tone(fluidui.TonePurple)))
}
```

## API

### NewBadge

```go
func NewBadge(text string, variant Variant) Element
```

### Variant

```go
type Variant string
```

Variant определяет внешний вид элемента управления. Его нулевое значение эквивалентно Default.

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

### Tone

```go
type Tone string
```

Tone — это именованный цвет компонента, не зависящий от его Variant: бейдж Success, предупреждение Warning, переключатель Purple, текст Muted. У каждого тона есть светлое и тёмное значения, выбираемые из активной темы. Чтобы задать собственный цвет, используйте Element.Color.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive — это цвет темы для разрушительных действий, который используется кнопкой Destructive в каждом оформлении, светлом и тёмном. Он предназначен для состояния ошибки, например для StatusDot неудачно завершившейся задачи. Tones не включает его в список, поскольку Variant Destructive уже придаёт элементу управления такой вид.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted — это менее заметный цвет текста темы в каждом оформлении, светлом и тёмном. Он предназначен для текста и типографики и не задаёт акцент элементу управления.

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

### Element.Tone

```go
func (e Element) Tone(t Tone) Element
```

Tone перекрашивает элемент с помощью именованного акцентного цвета. Его поддерживают Badge, Button, Toggle, ToggleGroup, Alert, Checkbox, Switch, Radio, Slider, Progress, Text и Typography.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBadge`, указав любое из приведённых выше имён.
