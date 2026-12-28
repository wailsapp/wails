---
title: "Карточка плана"
description: "Карточка плана показывает предложенный агентом план в формате Markdown до начала работы. В меню заголовка находятся действия с планом, а кнопки в нижней части позволяют пользователю продолжить планирование или приступить к выполнению."
slug: "experimental/fluidui/reference/components/plan-card"
sourcePath: "experimental/fluidui/reference/components/plan-card.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/plan-card-dark.webp?theme=dark" alt="Карточка плана с заголовком, тремя пронумерованными шагами, кнопкой меню в заголовке, кнопками «Продолжить планирование» и «Выполнить план», а также строкой состояния под ними" width="828" height="362">
<img src="/assets/fluidui/reference/plan-card-light.webp?theme=light" alt="Карточка плана с заголовком, тремя пронумерованными шагами, кнопкой меню в заголовке, кнопками «Продолжить планирование» и «Выполнить план», а также строкой состояния под ними" width="828" height="362">
</figure>

## Пример

Это код, который сформировал изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, принимающее такой элемент.

```go
func planCardExample() fluidui.Element {
	status := fluidui.NewText("Choose what happens to the plan", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPlanCard(fluidui.PlanCardProps{
			Text:    "# Apply config defaults before decoding\n\n1. Move `applyDefaults` ahead of `json.Unmarshal` in `LoadConfig`.\n2. Add a test for an empty path.\n3. Run `go test ./pkg/config/...`.",
			Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
			Buttons: []fluidui.PlanAction{
				{Value: "keep", Label: "Keep planning"},
				{Value: "implement", Label: "Implement plan", Primary: true},
			},
			OnAction: func(value string) { status.Widget.Text = "Chose: " + value },
		}).ID("plan"),
		status)
}
```

## API

### NewPlanCard

```go
func NewPlanCard(props PlanCardProps) Element
```

NewPlanCard — это карточка с планом, написанным в формате Markdown. Её заголовок содержит метку «План» и название: первый заголовок плана, который затем не включается в основную часть, либо «Предлагаемый план», если заголовков нет. Длинный план — более 20 строк или 900 символов — изначально свёрнут до первых десяти строк, которые плавно исчезают у края карточки. Расположенная ниже кнопка «Развернуть план» показывает его целиком, а кнопка «Свернуть план» снова сворачивает. Текст основной части можно выделять и копировать, а ссылки и таблицы в ней работают так же, как в любом MarkdownView. Используйте Into, чтобы получить доступ к соответствующему \*PlanCard:

	var plan *fluidui.PlanCard
	fluidui.NewPlanCard(fluidui.PlanCardProps{
		Text:    proposal,
		Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
		Buttons: []fluidui.PlanAction{{Value: "implement", Label: "Implement plan", Primary: true}, {Value: "revise", Label: "Keep planning"}},
		OnAction: func(value string) {
			if value == "copy" {
				_ = view.Clipboard.WriteText(plan.Text())
			}
		},
	}).Into(&plan)

### PlanCardProps

```go
type PlanCardProps struct {
	Text     string
	Actions  []SelectOption
	Buttons  []PlanAction
	Expanded bool
	OnAction func(value string)
}
```

PlanCardProps настраивает PlanCard. Text содержит план в формате Markdown, например план, предложенный агентом до начала работы. Actions заполняет меню «⋯» в заголовке карточки действиями с планом, например его копированием. Buttons размещает в нижней части карточки кнопки следующих действий, например «Выполнить план» и «Продолжить планирование». OnAction получает Value выбранного пользователем пункта меню или кнопки. Expanded задаёт изначально развёрнутое состояние длинного плана.

### PlanAction

```go
type PlanAction struct {
	Value, Label string
	Primary      bool
}
```

PlanAction — это кнопка в нижней части PlanCard, например «Выполнить план». Value — значение, которое получает OnAction, а Label — текст, который видит пользователь; оба поля обязательны. Primary отображает её как кнопку по умолчанию для действия, которое выбирает большинство пользователей.

### PlanCard

```go
type PlanCard struct {
	// contains filtered or unexported fields
}
```

PlanCard представляет предложенный агентом план в виде карточки на его временной шкале: название, план в формате Markdown и доступные пользователю действия с ним.

#### Методы

```go
func (p *PlanCard) Expanded() bool
```

Expanded сообщает, отображается ли план целиком. Короткий план всегда отображается целиком.

```go
func (p *PlanCard) Long() bool
```

Long сообщает, достаточно ли длинен план, чтобы его можно было свернуть.

```go
func (p *PlanCard) Root() *Widget
```

Root возвращает карточку.

```go
func (p *PlanCard) SetExpanded(expanded bool)
```

SetExpanded показывает план целиком либо сворачивает длинный план до первых строк.

```go
func (p *PlanCard) SetText(text string)
```

SetText заменяет план по мере поступления его потоковых данных или при получении новой редакции. Если план становится длинным, он сворачивается, если пользователь его не разворачивал.

```go
func (p *PlanCard) Text() string
```

Text возвращает план в исходном виде, включая название.

```go
func (p *PlanCard) Title() string
```

Title возвращает название плана: его первый заголовок или «Предлагаемый план».

Чтобы ознакомиться с этим API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPlanCard`, указав любое из приведённых выше имён.
