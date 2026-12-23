---
title: "Просмотр различий"
description: "Представление различий построчно показывает изменения между двумя текстами: старые и новые номера строк, маркеры плюса и минуса, а также строки с фоновой заливкой. Добавленные и удалённые строки сохраняют цвета синтаксической подсветки."
slug: "experimental/fluidui/reference/components/diff-view"
sourcePath: "experimental/fluidui/reference/components/diff-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/diff-view-dark.webp?theme=dark" alt="Объединённое представление различий для функции Go: одна удалённая строка выделена красным, две добавленные — зелёным, а слева показаны номера строк" width="828" height="319">
<img src="/assets/fluidui/reference/diff-view-light.webp?theme=light" alt="Объединённое представление различий для функции Go: одна удалённая строка выделена красным, две добавленные — зелёным, а слева показаны номера строк" width="828" height="319">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой объект.

```go
func diffViewExample() fluidui.Element {
	before := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg, err := load(path)\n\treturn cfg, err\n}\n"
	after := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg := defaults()\n\terr := load(path, &cfg)\n\treturn cfg, err\n}\n"
	// CompareText can take a while on large files; call it off the UI goroutine there.
	changes, err := fluidui.CompareText(context.Background(), before, after)
	if err != nil {
		return fluidui.NewText(err.Error(), fluidui.TextProps{})
	}
	return fluidui.NewDiffView(fluidui.DiffViewOptions{
		Diff:     changes,
		Language: syntax.Go,
		Flex:     &fluidui.FlexStyle{Height: fluidui.Px(215)},
	}).ID("config")
}
```

## API

### NewDiffView

```go
func NewDiffView(options DiffViewOptions) Element
```

NewDiffView — это объединённое представление различий с номерами строк и маркерами +/-. Значение Options.ID заменяется на id. Используйте Into, чтобы получить доступ к его \*DiffView.

### DiffViewOptions

```go
type DiffViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Diff       TextDiff
	Language   syntax.Language
}
```

### CompareText

```go
func CompareText(ctx context.Context, before, after string) (TextDiff, error)
```

CompareText вычисляет построчные различия без нормализации окончаний строк. Функцию можно выполнять в рабочей горутине. Отмена контекста ограничивает фазу сопоставления; для больших несопоставленных входных данных вместо работы с квадратичной сложностью выполняется полная замена.

### TextDiff

```go
type TextDiff struct {
	Lines                 []DiffLine
	Insertions, Deletions int
	// Coarse reports a large unmatched block shown as deletions then insertions.
	// All text remains represented; matching is bounded to four million cells.
	Coarse bool
}
```

### UI.AddDiffView

```go
func (ui *UI) AddDiffView(options DiffViewOptions) (*DiffView, error)
```

### DiffView

```go
type DiffView struct {
	// contains filtered or unexported fields
}
```

DiffView отображает объединённое построчное сравнение с номерами строк до и после изменения, маркерами +/- и заливкой строк с учётом темы. Для прокрутки и отрисовки области просмотра его документ использует TextView. Вычисляйте различия вне основного потока с помощью CompareText.

#### Методы

```go
func (d *DiffView) ChangeCount() int
```

ChangeCount подсчитывает непрерывные блоки изменений. В ScrollToChange используется нумерация с нуля.

```go
func (d *DiffView) ChangeRows() []int
```

```go
func (d *DiffView) Root() *Widget
```

```go
func (d *DiffView) ScrollToChange(index int) error
```

```go
func (d *DiffView) SetDiff(diff TextDiff) error
```

SetDiff копирует данные и сбрасывает прокрутку. Если тип строки некорректен, предыдущий документ остаётся неизменным. Текст строки различий должен содержать не более одной строки исходного текста.

```go
func (d *DiffView) SetLanguage(language syntax.Language) error
```


Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDiffView`, указав любое из приведённых выше имён.
