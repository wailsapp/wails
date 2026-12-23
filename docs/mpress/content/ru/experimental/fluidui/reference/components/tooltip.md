---
title: "Всплывающая подсказка"
description: "Всплывающая подсказка — это краткая подсказка, которая появляется рядом с элементом управления, когда на нём задерживается указатель или он получает фокус с клавиатуры. Её можно добавить к любому элементу с помощью WithTooltip, а WithTooltipOptions задаёт её сторону, выравнивание и ширину."
slug: "experimental/fluidui/reference/components/tooltip"
sourcePath: "experimental/fluidui/reference/components/tooltip.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tooltip-dark.webp?theme=dark" alt="Кнопка «Сохранить» с небольшой подсказкой под ней, выровненной по её левому краю и содержащей текст «Сохранить документ (Ctrl+S)», рядом с кнопкой «Поделиться»" width="313" height="151">
<img src="/assets/fluidui/reference/tooltip-light.webp?theme=light" alt="Кнопка «Сохранить» с небольшой подсказкой под ней, выровненной по её левому краю и содержащей текст «Сохранить документ (Ctrl+S)», рядом с кнопкой «Поделиться»" width="313" height="151">
</figure>

## Пример

Ниже приведён код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func tooltipExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		// Any element can have a tooltip. It shows on hover, and at once on keyboard focus.
		fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline}).ID("save").
			WithTooltip("Save the document (Ctrl+S)").
			WithTooltipOptions(fluidui.TooltipOptions{Side: fluidui.HoverBottom, Align: fluidui.HoverStart}),
		fluidui.NewButton("Share", fluidui.ButtonProps{Variant: fluidui.Outline}).
			WithTooltip("Anyone with the link can view").
			WithTooltipOptions(fluidui.TooltipOptions{MaxWidth: 160}))
}
```

## API

### Element.WithTooltip

```go
func (e Element) WithTooltip(text string) Element
```

WithTooltip добавляет всплывающую подсказку к корневому виджету элемента.

### Element.WithTooltipOptions

```go
func (e Element) WithTooltipOptions(options TooltipOptions) Element
```

WithTooltipOptions настраивает расположение, задержку и поведение WithTooltip при наведении указателя.

### TooltipOptions

```go
type TooltipOptions struct {
	Side              TooltipSide
	Align             TooltipAlign
	SideOffset        float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
	// MaxWidth limits the content's border-box width in logical pixels. Zero
	// preserves the natural width. A positive limit also fits the viewport.
	MaxWidth float64
	// OpenDelay overrides UI.TooltipTiming.OpenDelay; nil inherits it.
	OpenDelay *time.Duration
	// DisableHoverableContent closes the tooltip when the pointer leaves its trigger.
	DisableHoverableContent bool
}
```

TooltipOptions управляет прикреплённой всплывающей подсказкой. Значения по умолчанию соответствуют Australis: расположение сверху, выравнивание по центру, нулевое боковое смещение и включённая обработка столкновений с границами области просмотра. Измеренная стрелка размером 10px добавляется к SideOffset. Начало и конец определяются направлением текста элемента, вызывающего подсказку. Явно заданные положительные значения ширины и высоты TooltipBounds сохраняют ручное позиционирование.

### TooltipTiming

```go
type TooltipTiming struct {
	OpenDelay time.Duration
	SkipDelay time.Duration
}
```

TooltipTiming настраивает все прикреплённые всплывающие подсказки в пользовательском интерфейсе. По умолчанию OpenDelay равна нулю (Australis). NewUI использует SkipDelay длительностью 300ms: если после закрытия подсказки навести указатель на другой вызывающий элемент в течение этого интервала, новая подсказка откроется немедленно. Нулевое значение отключает пропуск задержки. При получении фокуса с клавиатуры подсказка всегда открывается немедленно. Отрицательные значения длительности обрабатываются как нулевые.

Чтобы просмотреть документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.WithTooltip`, указав любое из приведённых выше имён.
