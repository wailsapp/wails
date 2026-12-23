---
title: "Многострочное текстовое поле"
description: "Многострочное текстовое поле предназначено для ввода текста в несколько строк. Если текст не помещается, поле прокручивается; пользователь также может изменять его размер, перетаскивая угол."
slug: "experimental/fluidui/reference/components/textarea"
sourcePath: "experimental/fluidui/reference/components/textarea.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/textarea-dark.webp?theme=dark" alt="Многострочное текстовое поле с меткой Message, текстом-заполнителем и маркером изменения размера в углу; под ним — строка «0 символов»" width="588" height="274">
<img src="/assets/fluidui/reference/textarea-light.webp?theme=light" alt="Многострочное текстовое поле с меткой Message, текстом-заполнителем и маркером изменения размера в углу; под ним — строка «0 символов»" width="588" height="274">
</figure>

## Пример

Ниже приведён код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func textareaExample() fluidui.Element {
	count := fluidui.NewText("0 characters", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(380)},
		fluidui.NewLabel("Message").For("message"),
		fluidui.NewTextarea(fluidui.TextareaProps{
			Placeholder: "Tell us what you think",
			Resizable:   true,
			OnChange: func(text string) {
				count.Widget.Text = fmt.Sprintf("%d characters", len([]rune(text)))
			},
		}).ID("message").WithHeight(fluidui.Px(110)),
		count)
}
```

## API

### NewTextarea

```go
func NewTextarea(props TextareaProps) Element
```

### TextareaProps

```go
type TextareaProps = InputProps
```

Чтобы просмотреть этот API в терминале, выполните команду `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextarea`, указав любое из приведённых выше имён.
