---
title: "Индикатор состояния"
description: "Индикатор состояния — это небольшая цветная точка, которая показывает, выполняется ли что-либо, исправно ли оно работает, завершилось ли с ошибкой или находится не в сети. Свойство Label называет состояние для программ экранного доступа и отображается как всплывающая подсказка, поскольку одного цвета недостаточно."
slug: "experimental/fluidui/reference/components/status-dot"
sourcePath: "experimental/fluidui/reference/components/status-dot.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/status-dot-dark.webp?theme=dark" alt="Четыре строки, в каждой — цветная точка и подпись: янтарная точка для выполняющейся сборки, зелёная — для успешно пройденных тестов, красная — для неудачного развёртывания, серая — для агента не в сети" width="191" height="191">
<img src="/assets/fluidui/reference/status-dot-light.webp?theme=light" alt="Четыре строки, в каждой — цветная точка и подпись: янтарная точка для выполняющейся сборки, зелёная — для успешно пройденных тестов, красная — для неудачного развёртывания, серая — для агента не в сети" width="191" height="191">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, где принимается такой объект.

```go
func statusDotExample() fluidui.Element {
	dot := func(id string, props fluidui.StatusDotProps, label string) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewStatusDot(props).ID(id), fluidui.NewText(label, fluidui.TextProps{}).ID(id+"-label")).ID(id + "-row")
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10},
		dot("running", fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}, "Build running"),
		dot("passed", fluidui.StatusDotProps{Tone: fluidui.ToneSuccess, Label: "Passed"}, "Tests passed"),
		dot("failed", fluidui.StatusDotProps{Tone: fluidui.ToneDestructive, Label: "Failed"}, "Deploy failed"),
		dot("offline", fluidui.StatusDotProps{Tone: fluidui.ToneMuted, Label: "Offline"}, "Agent offline"))
}
```

## API

### NewStatusDot

```go
func NewStatusDot(props StatusDotProps) Element
```

NewStatusDot — это круглый индикатор размером 8 пикселей, цвет которого задаётся свойством props.Tone. Он выравнивается по центру строки рядом с текстом, состояние которого обозначает. Используйте Into, чтобы получить его \*StatusDot.

	var agent *fluidui.StatusDot
	fluidui.FlexRow(
		fluidui.NewStatusDot(fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}).Into(&agent),
		fluidui.Text("Claude Code"),
	).Gap(8)
	// when it finishes
	agent.SetPulse(false)
	agent.SetTone(fluidui.ToneSuccess)

### StatusDotProps

```go
type StatusDotProps struct {
	Tone Tone
	// Pulse fades the dot in and out, for something in progress. With
	// reduced motion the dot stays solid.
	Pulse bool
	Label string
}
```

StatusDotProps настраивает StatusDot. Tone задаёт его цвет: ToneWarning вместе с Pulse — для работающего агента, ToneSuccess — для бездействующего, ToneDestructive — для ошибки, а ToneMuted — для агента не в сети. ToneNone также использует приглушённый цвет. Label описывает значение точки, которое сама точка не отображает: это доступное имя и текст всплывающей подсказки. Точка без Label считается декоративной.

### Tone

```go
type Tone string
```

Tone — это именованный цвет компонента, не зависящий от его Variant: значок Success, предупреждение Warning, переключатель Purple, приглушённый текст Muted. У каждого тона есть светлое и тёмное значения, выбираемые из активной темы. Чтобы задать собственный цвет, используйте Element.Color.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive — это цвет темы для деструктивных действий, используемый кнопкой Destructive в каждом оформлении, светлом и тёмном. Он предназначен для состояния ошибки, например для StatusDot неудачно завершившейся задачи. Tones не включает его, поскольку Variant Destructive уже придаёт элементу управления такой вид.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted — это менее заметный цвет текста темы в каждом оформлении, светлом и тёмном. Он предназначен для текста и типографики и не задаёт элементу управления акцентный цвет.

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

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewStatusDot`, указав любое из приведённых выше имён.
