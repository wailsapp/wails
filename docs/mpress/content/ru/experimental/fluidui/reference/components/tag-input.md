---
title: "Поле ввода тегов"
description: "Поле ввода тегов содержит список коротких тегов. Клавиша Enter или запятая добавляет тег, клавиша Backspace или кнопка удаления удаляет его, а валидатор может отклонить тег с сообщением."
slug: "experimental/fluidui/reference/components/tag-input"
sourcePath: "experimental/fluidui/reference/components/tag-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tag-input-dark.webp?theme=dark" alt="Поле «Темы» с описанием под меткой и тремя тегами — go, gpu и desktop, каждый с кнопкой удаления; после них расположено пустое поле для добавления ещё одного тега" width="588" height="106">
<img src="/assets/fluidui/reference/tag-input-light.webp?theme=light" alt="Поле «Темы» с описанием под меткой и тремя тегами — go, gpu и desktop, каждый с кнопкой удаления; после них расположено пустое поле для добавления ещё одного тега" width="588" height="106">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func tagInputExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewTagInput(fluidui.TagInputOptions{
			Label:       "Topics",
			Description: "Press Enter or comma to add a tag.",
			Placeholder: "Add a topic",
			Tags:        []string{"go", "gpu", "desktop"},
			MaxTags:     6,
			Validate: func(tag string) error {
				if len(tag) < 2 {
					return fmt.Errorf("tags need at least two characters")
				}
				return nil
			},
		}))
}
```

## API

### NewTagInput

```go
func NewTagInput(options TagInputOptions) Element
```

NewTagInput позволяет редактировать список коротких значений, отображаемых в виде чипов. Значение Options.ID заменяется на id. Используйте Into, чтобы получить доступ к соответствующему \*TagInput.

### TagInputOptions

```go
type TagInputOptions struct {
	ID, Parent      string
	Tags            []string
	Separators      []rune
	Placeholder     string
	Label           string
	Description     string
	MaxTags         int
	AllowDuplicates bool
	Disabled        bool
	Invalid         bool
	Validate        func(string) error
	OnChange        func(TagInputState)
	Flex            *FlexStyle
}
```

TagInputOptions настраивает текстовый элемент управления с токенами. Теги являются значениями, а не дочерними виджетами, поэтому их смысл определяет приложение. Клавиша Enter и любой настроенный разделитель подтверждают черновое значение; оно также подтверждается при выходе из поля.

Если Separators равен nil, по умолчанию используется запятая. Непустое значение с пустым срезом позволяет подтверждать ввод только клавишей Enter. Validate выполняется после удаления пробелов по краям и проверок на дубликаты и MaxTags. При сравнении дубликатов регистр не учитывается, если не задан параметр AllowDuplicates. Все методы и функции обратного вызова должны выполняться в горутине обновления UI.

### TagInput

```go
type TagInput struct {
	// contains filtered or unexported fields
}
```

TagInput — это сохраняемое поле тегов. Кнопки чипов удаляют теги при активации указателем или с клавиатуры; поле чернового ввода сохраняет обычные возможности редактирования текста.

#### Методы

```go
func (t *TagInput) AddTag(value string) error
```

AddTag проверяет тег и добавляет его. Недопустимые значения сохраняются в Errors и передаются через OnChange; они никогда не заменяют текущие теги.

```go
func (t *TagInput) Error() error
```

Error возвращает последнюю ошибку валидации или nil.

```go
func (t *TagInput) Errors() []TagInputError
```

Errors возвращает копию текущих ошибок валидации.

```go
func (t *TagInput) RemoveTag(value string) bool
```

RemoveTag удаляет первый тег с точным совпадением и сообщает, существовал ли он.

```go
func (t *TagInput) Root() *Widget
```

Root возвращает сохраняемый корневой виджет.

```go
func (t *TagInput) SetTags(tags []string) error
```

SetTags после валидации заменяет принятые теги. Он вызывает OnChange, только если срез действительно изменился.

```go
func (t *TagInput) Tags() []string
```

Tags возвращает копию принятых тегов в порядке отображения.

### UI.AddTagInput

```go
func (ui *UI) AddTagInput(options TagInputOptions) (*TagInput, error)
```

AddTagInput монтирует поле ввода тегов и возвращает его контроллер. Parent и Flex задают расположение корневого элемента; само поле увеличивается по мере переноса чипов на дополнительные строки.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTagInput`, указав любое из приведённых выше имён.
