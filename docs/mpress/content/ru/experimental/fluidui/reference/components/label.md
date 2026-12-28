---
title: "Метка"
description: "Метка — это видимое название элемента управления. Связывание метки с элементом управления с помощью For позволяет щелчком по метке перевести фокус на элемент управления и задаёт ему доступное имя."
slug: "experimental/fluidui/reference/components/label"
sourcePath: "experimental/fluidui/reference/components/label.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/label-dark.webp?theme=dark" alt="Метка «Адрес электронной почты» над пустым текстовым полем с заполнителем name@example.com" width="475" height="134">
<img src="/assets/fluidui/reference/label-light.webp?theme=light" alt="Метка «Адрес электронной почты» над пустым текстовым полем с заполнителем name@example.com" width="475" height="134">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func labelExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(300)},
		// For links the label to its control: clicking the label focuses it.
		fluidui.NewLabel("Email address").For("email"),
		fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email"))
}
```

## API

### NewLabel

```go
func NewLabel(text string) Element
```

### Element.For

```go
func (e Element) For(controlID string) Element
```

For делает Label подписью элемента управления с указанным ID: нажатие на метку переводит фокус на элемент управления, а если это Checkbox, Switch, Radio или Toggle — активирует его так же, как щелчок непосредственно по самому элементу управления.

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewLabel` с любым из указанных выше имён.
