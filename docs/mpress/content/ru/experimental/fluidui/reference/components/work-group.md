---
title: "Рабочая группа"
description: "Рабочая группа сворачивает последовательность вызовов инструментов в одну строку, например «Выполнено команд: 2; прочитано файлов: 2», и раскрывается для их отображения. Пока работа выполняется, строка переливается."
slug: "experimental/fluidui/reference/components/work-group"
sourcePath: "experimental/fluidui/reference/components/work-group.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/work-group-dark.webp?theme=dark" alt="Свёрнутая рабочая группа с текстом «Выполнено команд: 2; прочитано файлов: 2» над раскрытой выполняющейся группой, в которой показаны завершённая операция Read и выполняющаяся команда go test" width="794" height="222">
<img src="/assets/fluidui/reference/work-group-light.webp?theme=light" alt="Свёрнутая рабочая группа с текстом «Выполнено команд: 2; прочитано файлов: 2» над раскрытой выполняющейся группой, в которой показаны завершённая операция Read и выполняющаяся команда go test" width="794" height="222">
</figure>

## Пример

Ниже приведён код, который сформировал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой элемент.

```go
func workGroupExample() fluidui.Element {
	step := func(id, name, summary string) fluidui.Element {
		return fluidui.NewToolCall(fluidui.ToolCallProps{Name: name, Summary: summary, Status: fluidui.ToolCallSucceeded, Quiet: true}).ID(id)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Ran 2 commands and read 2 files"},
			step("d1", "Read", "config.go"), step("d2", "Read", "config_test.go"),
			step("d3", "Bash", "go test ./..."), step("d4", "Bash", "go vet ./...")),
		fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Running go test ./...", Active: true, Open: true},
			step("l1", "Read", "main.go"),
			fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: fluidui.ToolCallRunning, Quiet: true})))
}
```

## API

### NewWorkGroup

```go
func NewWorkGroup(props WorkGroupProps, entries ...Element) Element
```

NewWorkGroup сворачивает записи — шаги агента, например строки ToolCall, — под однострочной сводкой с шевроном. Раскрыть группу и вывести список записей можно указателем, клавишей Enter или клавишей Space. В группе с одной записью сворачивать нечего, поэтому отображается только эта запись; строка сводки появляется после добавления второй записи. Append добавляет записи по мере работы агента. Для доступа к её \*WorkGroup используйте Into:

	var work *fluidui.WorkGroup
	fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Running go test", Active: true}, read, test).Into(&work)
	// when the run ends
	work.SetActive(false)
	work.SetSummary("Ran 1 command and read 1 file")

### WorkGroupProps

```go
type WorkGroupProps struct {
	Summary              string
	Active, Failed, Open bool
	OnOpenChange         func(bool)
}
```

WorkGroupProps настраивает WorkGroup. Summary — это строка, представляющая свёрнутые записи: например, после завершения работы «Выполнено команд: 3; прочитано файлов: 2», а при включённом Active — текущий шаг, например «Выполняется go test». Active запускает переливающуюся анимацию по сводке. Failed окрашивает сводку как ошибку, если последний шаг группы завершился неудачно. Open задаёт группе изначально раскрытое состояние. OnOpenChange вызывается, когда пользователь раскрывает или сворачивает группу.

### WorkGroup

```go
type WorkGroup struct {
	// contains filtered or unexported fields
}
```

WorkGroup сворачивает последовательные шаги агента, обычно строки ToolCall, под одной ненавязчивой строкой, чтобы длинная последовательность воспринималась как несколько предложений.

#### Методы

```go
func (g *WorkGroup) Active() bool
```

Active сообщает, отображает ли группа выполняющуюся работу.

```go
func (g *WorkGroup) Append(entries ...Element) error
```

Append добавляет записи в конец группы по мере выполнения агентом новых шагов.

```go
func (g *WorkGroup) Len() int
```

Len сообщает количество записей в группе.

```go
func (g *WorkGroup) Open() bool
```

Open сообщает, выводит ли группа список своих записей. Группа с одной записью всегда отображает её.

```go
func (g *WorkGroup) Root() *Widget
```

Root возвращает сворачиваемый виджет группы.

```go
func (g *WorkGroup) SetActive(active bool)
```

SetActive запускает или останавливает переливающуюся анимацию сводки. Неактивная группа не запрашивает кадры.

```go
func (g *WorkGroup) SetFailed(failed bool)
```

SetFailed окрашивает сводку как ошибку или возвращает обычное оформление.

```go
func (g *WorkGroup) SetOpen(open bool)
```

SetOpen раскрывает или сворачивает группу так же, как это сделал бы пользователь, поэтому вызывается OnOpenChange.

```go
func (g *WorkGroup) SetSummary(summary string)
```

SetSummary заменяет строку сводки.

```go
func (g *WorkGroup) Summary() string
```

Summary возвращает строку, представляющую свёрнутые записи.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewWorkGroup`, указав любое из приведённых выше имён.
