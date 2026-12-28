---
title: "Прокрутка сообщений"
description: "Область прокрутки сообщений хранит любые элементы в виде прокручиваемой истории, поэтому в чате можно сочетать сообщения, маркеры и ответы в формате Markdown. При добавлении старых сообщений в начало она сохраняет позицию чтения, а при добавлении новых в конец следует за последним сообщением."
slug: "experimental/fluidui/reference/components/message-scroller"
sourcePath: "experimental/fluidui/reference/components/message-scroller.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-scroller-dark.webp?theme=dark" alt="Прокручиваемая история с маркером «Сегодня», за которым чередуются сообщения пользователя и системы CI; справа расположена полоса прокрутки" width="810" height="526">
<img src="/assets/fluidui/reference/message-scroller-light.webp?theme=light" alt="Прокручиваемая история с маркером «Сегодня», за которым чередуются сообщения пользователя и системы CI; справа расположена полоса прокрутки" width="810" height="526">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func messageScrollerExample() fluidui.Element {
	return fluidui.NewMessageScroller(fluidui.MessageScrollerOptions{
		Padding: fluidui.AllEdges(12),
		Flex:    &fluidui.FlexStyle{Height: fluidui.Px(340)},
		Messages: []fluidui.Element{
			fluidui.NewMarker("Today", fluidui.MarkerProps{}),
			fluidui.NewMessage("Did the build finish?", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
			fluidui.NewMessage("Yes, all 214 tests passed.", fluidui.MessageProps{Author: "CI", Initials: "CI"}),
			fluidui.NewMessage("Great, can you tag a release?", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
			fluidui.NewMessage("Tagged v2.4.0 and started the publish job.", fluidui.MessageProps{Author: "CI", Initials: "CI"}),
			fluidui.NewMessage("Thank you!", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
		},
	})
}
```

## API

### NewMessageScroller

```go
func NewMessageScroller(options MessageScrollerOptions) Element
```

NewMessageScroller создаёт область беседы, которая сохраняет позицию чтения по мере поступления сообщений. Значение Options.ID заменяется значением id. Используйте Into для доступа к её \*MessageScroller.

### MessageScrollerOptions

```go
type MessageScrollerOptions struct {
	ID, Parent    string
	Bounds        Rect
	Flex          *FlexStyle
	Gap           float64
	Padding       Edges
	Follow        bool
	TailThreshold float64
	// MaxWidth caps the message column, centred in the scroller, so lines stay
	// readable in a wide window. Padding is inside it; the scroll area and its
	// scroll bar still span the full width. Zero means no cap.
	MaxWidth float64
	Messages []Element
	OnChange func(MessageScrollerState)
}
```

MessageScrollerOptions настраивает вертикальную историю сохранённых Elements. По умолчанию она начинается сверху. Параметр Follow начинает с последнего сообщения и следует за поступающим содержимым, пока читатель не прокрутит историю в сторону; при достижении конца следование возобновляется. Значение Gap по умолчанию составляет 12 логических пикселей, а значение TailThreshold — 2.

### UI.AddMessageScroller

```go
func (ui *UI) AddMessageScroller(options MessageScrollerOptions) (*MessageScroller, error)
```

### MessageScroller

```go
type MessageScroller struct {
	// contains filtered or unexported fields
}
```

MessageScroller привязывает перекомпоновку к первому видимому сообщению. Поэтому добавление истории в начало и изменение размера сохраняют позицию чтения, а не привязывают каждую перекомпоновку к нижнему краю. После изменения содержимого вызовите UI.Layout.

#### Методы

```go
func (s *MessageScroller) Append(messages ...Element) error
```

```go
func (s *MessageScroller) JumpToLatest()
```

```go
func (s *MessageScroller) Prepend(messages ...Element) error
```

```go
func (s *MessageScroller) Root() *Widget
```

```go
func (s *MessageScroller) ScrollToMessage(id string) error
```

ScrollToMessage по возможности совмещает верхний край сообщения с верхним краем области просмотра. Запрос также сохраняется до предстоящей компоновки после добавления сообщений в конец или начало.

```go
func (s *MessageScroller) SetFollow(enabled bool)
```

SetFollow включает или отключает следование. Явное включение перемещает к последнему сообщению; отключение оставляет текущую позицию чтения без изменений.

```go
func (s *MessageScroller) State() MessageScrollerState
```


Чтобы ознакомиться с этим API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessageScroller`, указав любое из приведённых выше имён.
