---
title: "Маркер"
description: "Маркер — это подписанная линия, которая разделяет сообщения в чате, например заголовок дня или место, с которого начинаются непрочитанные сообщения."
slug: "experimental/fluidui/reference/components/marker"
sourcePath: "experimental/fluidui/reference/components/marker.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/marker-dark.webp?theme=dark" alt="Маркер «Сегодня» над сообщением и расположенный ниже маркер «Непрочитанные сообщения» с примечанием о том, что здесь начинаются новые сообщения" width="828" height="271">
<img src="/assets/fluidui/reference/marker-light.webp?theme=light" alt="Маркер «Сегодня» над сообщением и расположенный ниже маркер «Непрочитанные сообщения» с примечанием о том, что здесь начинаются новые сообщения" width="828" height="271">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где допускается такое значение.

```go
func markerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewMarker("Today", fluidui.MarkerProps{}),
		fluidui.NewMessage("Let's pick this up tomorrow.", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}).ID("message"),
		fluidui.NewMarker("Unread messages", fluidui.MarkerProps{Unread: true, Description: "New activity starts here."}))
}
```

## API

### NewMarker

```go
func NewMarker(text string, props MarkerProps) Element
```

### MarkerProps

```go
type MarkerProps struct {
	Description string
	Unread      bool
}
```

Чтобы прочитать документацию по этому API в терминале, выполните команду `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarker`, указав любое из приведённых выше имён.
