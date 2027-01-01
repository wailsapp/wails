---
title: "Поле поиска"
description: "Поле поиска — это текстовое поле ввода со значком лупы и кнопкой очистки, предназначенное для поиска объектов в документе. Оно сообщает поисковый запрос и предоставляет действия перехода к предыдущему и следующему совпадениям."
slug: "experimental/fluidui/reference/components/search-field"
sourcePath: "experimental/fluidui/reference/components/search-field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/search-field-dark.webp?theme=dark" alt="Поле поиска со значком лупы, текстом-заполнителем «Найти файл» и шевронами перехода назад и вперёд справа; под ним расположена строка состояния с текстом «Файлов: 5»" width="511" height="137">
<img src="/assets/fluidui/reference/search-field-light.webp?theme=light" alt="Поле поиска со значком лупы, текстом-заполнителем «Найти файл» и шевронами перехода назад и вперёд справа; под ним расположена строка состояния с текстом «Файлов: 5»" width="511" height="137">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func searchFieldExample() fluidui.Element {
	files := []string{"README.md", "main.go", "main_test.go", "go.mod", "ui.go"}
	status := fluidui.NewText("5 files", fluidui.TextProps{})
	var matches []string
	step := 0
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(340)},
		fluidui.NewSearchField(fluidui.SearchFieldProps{
			Placeholder: "Find a file",
			OnChange: func(query string) {
				matches, step = nil, 0
				for _, f := range files {
					if query != "" && strings.Contains(f, strings.ToLower(query)) {
						matches = append(matches, f)
					}
				}
				status.Widget.Text = fmt.Sprintf("%d matches", len(matches))
			},
			OnNext: func() {
				if len(matches) > 0 {
					step = (step + 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
			OnPrevious: func() {
				if len(matches) > 0 {
					step = (step + len(matches) - 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
		}),
		status)
}
```

## API

### NewSearchField

```go
func NewSearchField(p SearchFieldProps) Element
```

NewSearchField возвращает SearchField в виде элемента. Используйте Into, чтобы получить его \*SearchField.

### SearchFieldProps

```go
type SearchFieldProps struct {
	Placeholder        string
	OnChange           func(query string)
	OnNext, OnPrevious func()
}
```

SearchFieldProps настраивает поле поиска: ввод запроса, подпись состояния и действия перехода к предыдущему и следующему совпадениям. Enter переходит к следующему совпадению, Shift+Enter — к предыдущему, а Escape очищает запрос.

### SearchField

```go
type SearchField struct {
	// contains filtered or unexported fields
}
```

SearchField — составной элемент. Используйте Element, чтобы добавить его в дерево, а затем методы, чтобы считывать и обновлять его состояние.

#### Методы

```go
func (s *SearchField) InputID() string
```

```go
func (s *SearchField) Query() string
```

```go
func (s *SearchField) SetQuery(q string)
```

```go
func (s *SearchField) SetStatus(text string)
```

SetStatus отображает количество совпадений, например «3 из 12».

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSearchField`, указав любое из приведённых выше имён.
