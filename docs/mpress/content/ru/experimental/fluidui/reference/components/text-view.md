---
title: "Представление текста"
description: "Представление текста отображает доступный только для чтения текст моноширинным шрифтом, при необходимости — с номерами строк и синтаксической подсветкой. Пользователь может прокручивать и выделять текст, а его копирование обеспечивает код приложения."
slug: "experimental/fluidui/reference/components/text-view"
sourcePath: "experimental/fluidui/reference/components/text-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-view-dark.webp?theme=dark" alt="Файл исходного кода Go с номерами строк и синтаксической подсветкой ключевых слов, строк и вызовов функций" width="814" height="425">
<img src="/assets/fluidui/reference/text-view-light.webp?theme=light" alt="Файл исходного кода Go с номерами строк и синтаксической подсветкой ключевых слов, строк и вызовов функций" width="814" height="425">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой объект.

```go
func textViewExample() fluidui.Element {
	return fluidui.NewTextView(fluidui.TextViewOptions{
		Text: `package main

import (
	"log"
	"net/http"
)

func main() {
	http.Handle("/", http.FileServer(http.Dir("public")))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
`,
		Language:    syntax.Go,
		LineNumbers: true,
		Flex:        &fluidui.FlexStyle{Height: fluidui.Px(270)},
	}).ID("server")
}
```

## API

### NewTextView

```go
func NewTextView(options TextViewOptions) Element
```

NewTextView — прокручиваемый текстовый документ, доступный только для чтения. Options.ID заменяется значением id. Используйте Into, чтобы получить доступ к его \*TextView.

### TextViewOptions

```go
type TextViewOptions struct {
	ID, Parent, Text string
	Bounds           Rect
	Flex             *FlexStyle
	LineNumbers      bool
	Language         syntax.Language
}
```

TextViewOptions настраивает доступный только для чтения моноширинный документ без переноса строк. Копирование обеспечивает приложение; Text возвращает исходный текст без изменений, включая символы новой строки.

### UI.AddTextView

```go
func (ui *UI) AddTextView(options TextViewOptions) (*TextView, error)
```

### TextView

```go
type TextView struct {
	// contains filtered or unexported fields
}
```

TextView отрисовывает только видимые строки и использует стандартные нативные полосы прокрутки. Это средство предварительного просмотра документа, а не редактор: пользовательский интерфейс для выделения или изменения текста отсутствует.

#### Методы

```go
func (v *TextView) Root() *Widget
```

```go
func (v *TextView) SetLanguage(language syntax.Language) error
```

```go
func (v *TextView) SetText(text string) error
```

SetText заменяет документ и возвращает прокрутку в левый верхний угол.

```go
func (v *TextView) Text() string
```


Чтобы ознакомиться с этим API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextView`, указав любое из приведённых выше имён.
