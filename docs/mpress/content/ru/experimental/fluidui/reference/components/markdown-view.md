---
title: "Представление Markdown"
description: "Представление Markdown отображает форматированный текст: заголовки, списки, таблицы, блоки кода, ссылки и изображения. Оно переносит текст по своей ширине, поддерживает прокрутку и выделение текста пользователем, а щелчки по ссылкам передаёт вашему коду вместо их открытия."
slug: "experimental/fluidui/reference/components/markdown-view"
sourcePath: "experimental/fluidui/reference/components/markdown-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/markdown-view-dark.webp?theme=dark" alt="Документ Markdown с заголовком «Начало работы», ссылкой, таблицей команд из двух столбцов, блоком кода Go и строкой ниже для последней ссылки" width="723" height="469">
<img src="/assets/fluidui/reference/markdown-view-light.webp?theme=light" alt="Документ Markdown с заголовком «Начало работы», ссылкой, таблицей команд из двух столбцов, блоком кода Go и строкой ниже для последней ссылки" width="723" height="469">
</figure>

## Пример

Это код, который отрисовал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func markdownViewExample() fluidui.Element {
	status := fluidui.NewText("Links report where they point", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewMarkdownView(fluidui.MarkdownViewOptions{
			Text: "# Getting started\n\nInstall the CLI, then read the [guide](https://wails.io/docs).\n\n" +
				"| Command | What it does |\n| --- | --- |\n| `wails3 init` | Create a project |\n| `wails3 dev` | Run with live reload |\n\n" +
				"```go\napp := application.New(application.Options{Name: \"notes\"})\n```\n",
			Flex:   &fluidui.FlexStyle{Height: fluidui.Px(290)},
			OnLink: func(url string) { status.Widget.Text = "Link: " + url },
		}).ID("readme"),
		status)
}
```

## API

### NewMarkdownView

```go
func NewMarkdownView(options MarkdownViewOptions) Element
```

NewMarkdownView — это документ Markdown в обычной области прокрутки или, при использовании Options.AutoHeight, столбец высотой с документ. Значение Options.ID заменяется на id. Используйте Into, чтобы получить доступ к его \*MarkdownView.

### MarkdownViewOptions

```go
type MarkdownViewOptions struct {
	ID, Parent string
	Text       string
	Bounds     Rect
	Flex       *FlexStyle
	// AutoHeight lays the document out at its natural height for the width it
	// is given, with no scroll area of its own, so that it sits in a
	// MessageScroller or a FlexColumn like a paragraph: a chat reply, say. It
	// measures again when its width or its text changes. Whatever holds it does
	// the scrolling, and a Height or MaxHeight in Flex is ignored. Selection,
	// links, tables and code blocks work as usual.
	AutoHeight bool
	// Images configures inline image sources and their display limits.
	Images MarkdownImageOptions
	// Padding is the space around the document. Nil keeps 16 on every side.
	// A transcript sets it smaller so a reply lines up with the rows around it.
	Padding *Edges
	// OnLink receives a sanitised destination after a click, Enter or Space.
	// The viewer never launches a browser itself. Links with active content
	// schemes (javascript:, data:, vbscript:, file:) are not activated.
	OnLink func(url string)
}
```

MarkdownViewOptions настраивает доступный только для чтения документ Markdown. Средство просмотра прокручивается по вертикали, переносит текст по ширине области просмотра и отрисовывает текст и фигуры на GPU тем же способом, что и остальные компоненты библиотеки.

### UI.AddMarkdownView

```go
func (ui *UI) AddMarkdownView(options MarkdownViewOptions) (*MarkdownView, error)
```

AddMarkdownView монтирует нативный документ Markdown в обычной области прокрутки. Для компоновки текста используется средство измерения интерфейса, а если вызывающий код без графического интерфейса его не предоставил — детерминированный резервный механизм.

### MarkdownView

```go
type MarkdownView struct {
	// contains filtered or unexported fields
}
```

MarkdownView — это сохраняемый нативный документ. SetText повторно разбирает исходный текст и, как TextView, возвращает область просмотра к началу.

#### Методы

```go
func (v *MarkdownView) CopyMarkdownSelection() error
```

CopyMarkdownSelection записывает исходный Markdown затронутых блоков в буфер обмена основной системы, если доступно сопоставление с исходным текстом.

```go
func (v *MarkdownView) CopySelection() error
```

CopySelection записывает выделенный обычный текст в буфер обмена основной системы. Если выделение пусто, содержимое буфера обмена не изменяется. Средство просмотра никогда не записывает HTML.

```go
func (v *MarkdownView) Images() []MarkdownImage
```

Images возвращает изображения в текущей компоновке. Чтобы получить данные о завершённых загрузках и окончательных границах изображений, вызовите Layout после WaitForImages.

```go
func (v *MarkdownView) Root() *Widget
```

```go
func (v *MarkdownView) SelectAll()
```

SelectAll выделяет весь обычный текст документа.

```go
func (v *MarkdownView) SelectedMarkdown() (string, bool)
```

SelectedMarkdown возвращает исходный нормализованный Markdown, соответствующий выделенным визуальным строкам. Частичное выделение расширяется до всего исходного блока, лежащего в основе каждой затронутой строки, поэтому результат всегда представляет собой допустимый Markdown. Логическое значение равно false, если хотя бы у одной затронутой строки отсутствует диапазон в исходном тексте.

```go
func (v *MarkdownView) SelectedText() string
```

SelectedText возвращает выделенный текст в порядке документа. Визуальные строки, образованные автоматическим переносом, объединяются; жёсткие разрывы и границы блоков сохраняются как символы новой строки.

```go
func (v *MarkdownView) Selection() (anchor, caret int)
```

Selection возвращает якорь и активную каретку в виде смещений в рунах относительно сведённого обычного текста документа.

```go
func (v *MarkdownView) SetSelection(anchor, caret int)
```

SetSelection устанавливает якорь и активную каретку. Смещения ограничиваются диапазоном текущего обычного текста. Для выделения требуется уже измеренный документ; вызывайте этот метод после компоновки или из обработчика события.

```go
func (v *MarkdownView) SetText(text string) error
```

SetText заменяет исходный текст и возвращает средство просмотра к началу. Представление с AutoHeight принимает высоту нового документа при следующей компоновке.

```go
func (v *MarkdownView) Text() string
```

```go
func (v *MarkdownView) WaitForImages(ctx context.Context) error
```

WaitForImages блокирует выполнение, пока не завершится загрузка всех ожидающих изображений или пока не завершится ctx. Вызывайте его из горутины приложения; декодирование изображений никогда не выполняется в горутине пользовательского интерфейса, поэтому представление тем временем может продолжать отрисовывать заполнители.

Чтобы прочитать документацию этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarkdownView` с любым из приведённых выше имён.
