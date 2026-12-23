---
title: "Группа переключателей"
description: "Группа переключателей предлагает несколько вариантов, из которых выбирается ровно один. Между ними можно перемещаться клавишами со стрелками, а отдельные варианты можно отключать."
slug: "experimental/fluidui/reference/components/radio-group"
sourcePath: "experimental/fluidui/reference/components/radio-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/radio-group-dark.webp?theme=dark" alt="Четыре варианта с переключателями: Starter (выбран), Pro, Team и затенённый Enterprise; под ними строка «План: Starter»" width="178" height="262">
<img src="/assets/fluidui/reference/radio-group-light.webp?theme=light" alt="Четыре варианта с переключателями: Starter (выбран), Pro, Team и затенённый Enterprise; под ними строка «План: Starter»" width="178" height="262">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, где принимается такое значение.

```go
func radioGroupExample() fluidui.Element {
	status := fluidui.NewText("Plan: Starter", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewRadioGroup(fluidui.RadioGroupProps{
			Value: "starter",
			Options: []fluidui.Choice{
				{Value: "starter", Text: "Starter"},
				{Value: "pro", Text: "Pro"},
				{Value: "team", Text: "Team"},
				{Value: "enterprise", Text: "Enterprise", Disabled: true},
			},
			OnChange: func(plan string) { status.Widget.Text = "Plan: " + plan },
		}).ID("plan"),
		status)
}
```

## API

### NewRadioGroup

```go
func NewRadioGroup(props RadioGroupProps) Element
```

NewRadioGroup добавляет каждому варианту переключатель и понятную текстовую метку. Состояние группы и навигация с клавиатуры используют существующую модель взаимодействия с переключателями.

### RadioGroupProps

```go
type RadioGroupProps struct {
	Options  []Choice
	Value    string
	Disabled bool
	OnChange func(string)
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

Чтобы просмотреть этот API в терминале, выполните команду `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRadioGroup`, указав любое из приведённых выше имён.
