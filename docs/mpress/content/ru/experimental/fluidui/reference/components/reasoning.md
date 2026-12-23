---
title: "Рассуждение"
description: "Строка рассуждения показывает, о чём модель думала перед ответом. Её можно свернуть; пока модель продолжает думать, в строке отображается мерцающая надпись «Размышление»."
slug: "experimental/fluidui/reference/components/reasoning"
sourcePath: "experimental/fluidui/reference/components/reasoning.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/reasoning-dark.webp?theme=dark" alt="Две строки рассуждений: открытая строка «Результат размышления» с двумя абзацами Markdown и всё ещё активная строка «Размышление»" width="796" height="249">
<img src="/assets/fluidui/reference/reasoning-light.webp?theme=light" alt="Две строки рассуждений: открытая строка «Результат размышления» с двумя абзацами Markdown и всё ещё активная строка «Размышление»" width="796" height="249">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, принимающее такой объект.

```go
func reasoningExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewReasoning(fluidui.ReasoningProps{
			Open: true,
			Text: "The user wants the **defaults** applied before the file is read.\n\nThe loader zeroes the struct, so the defaults are lost. I'll apply them first, then decode.",
		}),
		// An active row says "Thinking" and shimmers until you set it inactive.
		fluidui.NewReasoning(fluidui.ReasoningProps{Active: true, Text: "Let me check the tests"}))
}
```

## API

### NewReasoning

```go
func NewReasoning(props ReasoningProps) Element
```

NewReasoning — это строка для рассуждения модели на временной шкале агента. В закрытом состоянии она занимает одну строку: значок мозга; мерцающая надпись «Размышление», пока свойство Active включено, или надпись «Результат размышления» после завершения; затем начало рассуждения в виде простого текста приглушённого цвета, обрезанного по размеру, и шеврон. Строку можно открыть указателем, клавишей Enter или пробелом. Под меткой появится рассуждение в формате Markdown приглушённого цвета. Длинное рассуждение прокручивается в пределах ограниченной высоты. Пока строка активна и открыта, новейший текст остаётся в области видимости, если только читатель не прокрутил её вверх для чтения. BindOpen открывает и закрывает строку. Чтобы получить доступ к её \*Reasoning, используйте Into:

	var thought *fluidui.Reasoning
	fluidui.NewReasoning(fluidui.ReasoningProps{Active: true}).Into(&thought)
	// as deltas stream in
	thought.AppendText(delta)
	// when the model stops thinking
	thought.SetActive(false)

### ReasoningProps

```go
type ReasoningProps struct {
	Text         string
	Active, Open bool
	OnOpenChange func(bool)
}
```

ReasoningProps настраивает строку Reasoning. Text содержит рассуждение модели в формате Markdown. Active означает, что модель продолжает думать: в строке отображается мерцающая надпись «Размышление», а после отключения этого свойства — «Результат размышления». Open задаёт строку изначально открытой. OnOpenChange вызывается, когда пользователь открывает или закрывает строку.

### Reasoning

```go
type Reasoning struct {
	// contains filtered or unexported fields
}
```

Reasoning представляет размышления модели на временной шкале агента: это неброская строка, которую можно открыть, чтобы увидеть рассуждение целиком.

#### Методы

```go
func (c *Reasoning) Active() bool
```

Active сообщает, продолжает ли модель думать.

```go
func (c *Reasoning) AppendText(delta string)
```

AppendText добавляет порцию потоковых данных в конец рассуждения по мере её поступления от модели.

```go
func (c *Reasoning) Open() bool
```

Open сообщает, отображает ли строка рассуждение целиком.

```go
func (c *Reasoning) Root() *Widget
```

Root возвращает сворачиваемый виджет строки.

```go
func (c *Reasoning) SetActive(active bool)
```

SetActive задаёт, продолжает ли модель думать: отображается мерцающая надпись «Размышление» либо надпись «Результат размышления». Неактивная строка не запрашивает кадры.

```go
func (c *Reasoning) SetOpen(open bool)
```

SetOpen открывает или закрывает строку так же, как это сделал бы пользователь, поэтому вызывается OnOpenChange.

```go
func (c *Reasoning) SetText(text string)
```

SetText заменяет рассуждение.

```go
func (c *Reasoning) Text() string
```

Text возвращает рассуждение в формате Markdown.

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewReasoning`, указав любое из приведённых выше имён.
