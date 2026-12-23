---
title: "Группа переключателей"
description: "Группа переключателей — это ряд взаимосвязанных переключателей. По умолчанию одновременно может быть включён только один, как в группе радиокнопок; при использовании Multiple можно включить любое количество."
slug: "experimental/fluidui/reference/components/toggle-group"
sourcePath: "experimental/fluidui/reference/components/toggle-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toggle-group-dark.webp?theme=dark" alt="Объединённый ряд из трёх контурных переключателей со значками: «Слева» (нажат и подсвечен), «По центру» и «Справа»; ниже — строка «Выравнивание: по левому краю», а затем второй ряд: «Полужирный», «Курсив» и «Подчёркнутый», причём «Полужирный» и «Курсив» нажаты" width="439" height="217">
<img src="/assets/fluidui/reference/toggle-group-light.webp?theme=light" alt="Объединённый ряд из трёх контурных переключателей со значками: «Слева» (нажат и подсвечен), «По центру» и «Справа»; ниже — строка «Выравнивание: по левому краю», а затем второй ряд: «Полужирный», «Курсив» и «Подчёркнутый», причём «Полужирный» и «Курсив» нажаты" width="439" height="217">
</figure>

## Пример

Это код, создавший изображение выше. Он возвращает `Element`, который можно поместить в любое место, где дерево окна принимает такое значение.

```go
func toggleGroupExample() fluidui.Element {
	status := fluidui.NewText("Alignment: left", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		// A single-choice group behaves like a set of radio buttons.
		fluidui.NewToggleGroup(fluidui.ToggleGroupProps{
			Variant: fluidui.Outline,
			Values:  []string{"left"},
			Options: []fluidui.Choice{
				{Value: "left", Text: "Left", Icons: fluidui.IconSlots{Leading: lucide.TextAlignStart}},
				{Value: "center", Text: "Centre", Icons: fluidui.IconSlots{Leading: lucide.TextAlignCenter}},
				{Value: "right", Text: "Right", Icons: fluidui.IconSlots{Leading: lucide.TextAlignEnd}},
			},
			OnChange: func(values []string) {
				if len(values) > 0 {
					status.Widget.Text = "Alignment: " + values[0]
				}
			},
		}),
		status,
		// Multiple lets several be on at once.
		fluidui.NewToggleGroup(fluidui.ToggleGroupProps{
			Variant:  fluidui.Outline,
			Multiple: true,
			Values:   []string{"bold", "italic"},
			Options: []fluidui.Choice{
				{Value: "bold", Text: "Bold"},
				{Value: "italic", Text: "Italic"},
				{Value: "underline", Text: "Underline"},
			},
		}))
}
```

## API

### NewToggleGroup

```go
func NewToggleGroup(props ToggleGroupProps) Element
```

### ToggleGroupProps

```go
type ToggleGroupProps struct {
	Options            []Choice
	Values             []string
	Multiple, Disabled bool
	Variant            Variant
	// Spaced separates the segments with a gap, each fully rounded. By default
	// segments are attached and only the outer ends of the group are rounded.
	Spaced   bool
	OnChange func([]string)
}
```

### Choice

```go
type Choice struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the label where the component draws them
	// (toggle groups); other components ignore it.
	Icons IconSlots
}
```

Choice описывает одно значение в группе выбора с сохраняемым состоянием.

### Variant

```go
type Variant string
```

Variant задаёт внешний вид элемента управления. Нулевое значение эквивалентно Default.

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

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToggleGroup`, указав любое из приведённых выше имён.
