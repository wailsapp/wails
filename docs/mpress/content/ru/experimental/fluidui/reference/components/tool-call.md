---
title: "Вызов инструмента"
description: "Вызов инструмента — это одна строка с информацией о работе агента: название инструмента, краткое описание в одну строку и состояние. При раскрытии отображаются входные и выходные данные с цветовым выделением для JSON, различий или кода."
slug: "experimental/fluidui/reference/components/tool-call"
sourcePath: "experimental/fluidui/reference/components/tool-call.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tool-call-dark.webp?theme=dark" alt="Четыре строки вызовов инструментов: завершённый Read, раскрытый Edit с цветным отображением различий, выполняющийся Bash и завершившийся ошибкой Bash" width="828" height="488">
<img src="/assets/fluidui/reference/tool-call-light.webp?theme=light" alt="Четыре строки вызовов инструментов: завершённый Read, раскрытый Edit с цветным отображением различий, выполняющийся Bash и завершившийся ошибкой Bash" width="828" height="488">
</figure>

## Пример

Это код, которым создано изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, принимающее такой элемент.

```go
func toolCallExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Read", Summary: "pkg/config/config.go", Status: fluidui.ToolCallSucceeded}),
		fluidui.NewToolCall(fluidui.ToolCallProps{
			Name: "Edit", Summary: "config.go, +2 -1", Status: fluidui.ToolCallSucceeded, Open: true,
			Output:         "@@ -10,3 +10,4 @@\n-\tcfg, err := load(path)\n+\tcfg := defaults()\n+\terr := load(path, &cfg)\n \treturn cfg, err",
			OutputLanguage: syntax.Diff,
		}).ID("edit"),
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: fluidui.ToolCallRunning}),
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go vet ./...", Status: fluidui.ToolCallFailed}))
}
```

## API

### NewToolCall

```go
func NewToolCall(props ToolCallProps) Element
```

NewToolCall — это строка для одного вызова инструмента агентом. В свёрнутом виде она занимает одну строку: пока вызов выполняется, отображается индикатор загрузки, а после успешного или неудачного завершения — галочка или крестик; далее моноширинным шрифтом указано название инструмента, приглушённым цветом — описание, а затем — шеврон. Строку можно раскрыть указателем, клавишей Enter или пробелом. В раскрытом виде входные и выходные данные отображаются в доступных только для чтения моноширинных блоках, которые прокручиваются при превышении ограниченной высоты. Выходные данные неудачного вызова обрамляются цветом деструктивного действия. BindOpen раскрывает и сворачивает строку, а BindEnabled отключает её. Используйте Into для доступа к её \*ToolCall:

	var call *fluidui.ToolCall
	fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...",
		Input: `{"command": "go test ./..."}`, InputLanguage: syntax.JSON}).Into(&call)
	// when the result arrives
	call.SetOutput(result)
	call.SetStatus(fluidui.ToolCallSucceeded)

### ToolCallProps

```go
type ToolCallProps struct {
	Name, Summary                 string
	Status                        ToolCallStatus
	Input, Output                 string
	InputLanguage, OutputLanguage syntax.Language
	Open, Quiet                   bool
	OnOpenChange                  func(bool)
}
```

ToolCallProps настраивает ToolCall. Обязательное поле Name задаёт инструмент, например Bash или Edit. Summary содержит однострочное описание вызова, например команду или файл, сокращённое до доступной длины. Поля Input и Output отображаются при раскрытии строки, причём каждое — только при наличии текста; синтаксис подсвечивается согласно InputLanguage и OutputLanguage: syntax.JSON для аргументов, syntax.Diff для изменений. Open задаёт начальное раскрытое состояние строки. OnOpenChange вызывается, когда пользователь раскрывает или сворачивает её. Quiet убирает карточку у свёрнутой строки, оставляя саму строку и эффект при наведении, что удобно для временных шкал с большим количеством вызовов; раскрытая строка в любом случае отображается в рамке.

### ToolCallStatus

```go
type ToolCallStatus string
```

ToolCallStatus показывает, до какого состояния дошёл вызов инструмента агентом.

```go
const (
	ToolCallRunning   ToolCallStatus = "running"
	ToolCallSucceeded ToolCallStatus = "succeeded"
	ToolCallFailed    ToolCallStatus = "failed"
)
```

Пустое состояние соответствует ToolCallRunning: вызов считается выполняющимся, пока не сообщит о результате.

### ToolCall

```go
type ToolCall struct {
	// contains filtered or unexported fields
}
```

ToolCall — это один вызов инструмента на временной шкале агента: компактная строка, которую можно раскрыть, чтобы увидеть входные и выходные данные.

#### Методы

```go
func (c *ToolCall) Open() bool
```

Open сообщает, раскрыта ли строка.

```go
func (c *ToolCall) Output() string
```

Output возвращает выходные данные вызова.

```go
func (c *ToolCall) Root() *Widget
```

Root возвращает сворачиваемый виджет строки.

```go
func (c *ToolCall) SetOpen(open bool)
```

SetOpen раскрывает или сворачивает строку так же, как это сделал бы пользователь, поэтому вызывается OnOpenChange.

```go
func (c *ToolCall) SetOutput(output string)
```

SetOutput заменяет выходные данные, которые отображаются после появления текста по мере потокового поступления результата. Позиция прокрутки читателя сохраняется.

```go
func (c *ToolCall) SetStatus(status ToolCallStatus)
```

SetStatus изменяет значок состояния и доступное имя. Неизвестное состояние игнорируется.

```go
func (c *ToolCall) SetSummary(summary string)
```

SetSummary заменяет однострочное описание, например «Изменено файлов: 3» после завершения вызова.

```go
func (c *ToolCall) Status() ToolCallStatus
```

Status возвращает текущее состояние вызова.

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToolCall`, указав любое из приведённых выше имён.
