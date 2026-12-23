---
title: "Терминал"
description: "Терминал отображает вывод программы командной строки с цветами, перемещением курсора и буфером прокрутки, а также передаёт нажатия клавиш пользователя вашему коду. Он не запускает процесс: вы подключаете его к собственному псевдотерминалу."
slug: "experimental/fluidui/reference/components/terminal"
sourcePath: "experimental/fluidui/reference/components/terminal.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/terminal-dark.webp?theme=dark" alt="Кнопка «Запустить тесты» над терминалом с зелёным приглашением, командой go test, одной строкой успешно прошедшего проверку пакета, одной строкой с красной надписью FAIL и новым приглашением" width="408" height="399">
<img src="/assets/fluidui/reference/terminal-light.webp?theme=light" alt="Кнопка «Запустить тесты» над терминалом с зелёным приглашением, командой go test, одной строкой успешно прошедшего проверку пакета, одной строкой с красной надписью FAIL и новым приглашением" width="408" height="399">
</figure>

## Пример

Это код, создавший изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой объект.

```go
func terminalExample() fluidui.Element {
	var term *fluidui.Terminal
	run := func() {
		// A terminal takes the bytes a program prints, escape codes included.
		// Write only works once the terminal is on screen, so do it from an event.
		_ = term.Clear()
		_, _ = term.Write([]byte("\x1b[32m$\x1b[0m go test ./...\r\n" +
			"ok    app/config  0.012s\r\n" +
			"\x1b[31mFAIL\x1b[0m  app/server  0.140s\r\n" +
			"\x1b[32m$\x1b[0m "))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Run tests", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: run}).ID("run"),
		fluidui.NewTerminal(fluidui.TerminalOptions{
			Columns: 44,
			Rows:    5,
			// Connect OnInput to your own process or PTY.
			OnInput: func(keys string) { _, _ = term.Write([]byte(keys)) },
		}).Into(&term))
}
```

## API

### NewTerminal

```go
func NewTerminal(options TerminalOptions) Element
```

NewTerminal — терминал с прокруткой. Доступный через Into объект \*Terminal реализует io.Writer и принимает управляющие последовательности ANSI, разделённые между операциями записи. Значение Options.ID заменяется на id.

### TerminalOptions

```go
type TerminalOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Columns    int
	Rows       int
	Scrollback int
	FontSize   float64
	// PauseFollow keeps the current scroll position when new output arrives.
	// By default output follows the newest line.
	PauseFollow bool
	// OnInput receives typed characters and terminal key sequences when the
	// terminal is focused. Connect it to the input side of an application-owned
	// PTY or process session.
	OnInput func(string)
	// OnLocalEchoChanged tells the PTY owner whether typed characters should be
	// echoed locally. Apply the value to the PTY's echo setting so SRM mode 12
	// does not display each input character twice.
	OnLocalEchoChanged func(enabled bool)
	// OnResponse receives replies to terminal capability and cursor-position
	// queries from the connected application.
	OnResponse func(string)
	// OnResize is called when a terminal control sequence changes the cell
	// geometry, such as DEC private mode 3 (80/132-column mode). Applications
	// connected to a PTY should apply the reported size to the PTY.
	OnResize func(columns, rows int)
	// Answerback is sent to the host when it transmits ENQ (Ctrl-E). The
	// default is empty, matching terminals without a configured answerback.
	Answerback string
	// OnTitle receives window-title changes requested with OSC 0 or OSC 2.
	OnTitle func(string)
	// OnLink receives a URI when the user clicks text marked with OSC 8. The
	// application decides whether and how to open the URI.
	OnLink func(string)
	// Theme overrides the inherited UI palette. The value is copied.
	Theme *TerminalTheme
}
```

TerminalOptions настраивает нативный терминал с прокруткой. Компонент отображает вывод, записанный через Terminal.Write; он не запускает процесс и не владеет PTY. Вызывайте Resize при изменении геометрии подключённого PTY.

### UI.AddTerminal

```go
func (ui *UI) AddTerminal(options TerminalOptions) (*Terminal, error)
```

AddTerminal добавляет терминал с прокруткой в сохраняемый пользовательский интерфейс. Возвращаемый компонент реализует io.Writer и может принимать произвольные фрагменты, включая управляющие последовательности ANSI, разделённые между последовательными вызовами Write.

### Terminal

```go
type Terminal struct {
	// contains filtered or unexported fields
}
```

Terminal — сохраняемый компонент ANSI-терминала. Вызывайте Write и SendInput из горутины пользовательского интерфейса. Его экран, положение курсора и смещение прокрутки сохраняются при перерисовках и смене активной темы.

#### Методы

```go
func (t *Terminal) Clear() error
```

Clear очищает буфер прокрутки и перемещает курсор в начальную позицию, не изменяя его стиль SGR, что соответствует распространённой терминальной последовательности CSI 2J + home.

```go
func (t *Terminal) CopySelection() bool
```

CopySelection копирует выделенные ячейки терминала в буфер обмена основной системы. Метод возвращает false, если непустое выделение отсутствует или буфер обмена не поддерживается.

```go
func (t *Terminal) Resize(columns, rows int) error
```

Resize изменяет геометрию ячеек терминала, сохраняя видимый текст. Число столбцов и строк должно быть положительным и не превышать ограничение памяти компонента.

```go
func (t *Terminal) Root() *Widget
```

Root возвращает виджет области прокрутки терминала для компоновки и поиска.

```go
func (t *Terminal) SendInput(data string) error
```

SendInput записывает байты в обработчик ввода приложения. Этот метод полезен для передачи вставленного текста, отчётов мыши и других входных данных, не являющихся событиями клавиатуры.

```go
func (t *Terminal) SendPaste(text string) error
```

SendPaste передаёт вставленный текст с маркерами bracketed paste, если подключённое приложение включило этот режим терминала.

```go
func (t *Terminal) SetFollowOutput(follow bool) error
```

SetFollowOutput определяет, будет ли поступающий вывод удерживать представление в конце.

```go
func (t *Terminal) SetTheme(theme *TerminalTheme) error
```

SetTheme заменяет пользовательскую палитру. Передайте nil, чтобы наследовать активную тему пользовательского интерфейса. Переданное значение копируется, поэтому его последующие изменения вызывающим кодом не влияют на терминал.

```go
func (t *Terminal) Write(p []byte) (int, error)
```

Write обрабатывает текст UTF-8 и управляющие последовательности ANSI. Последовательности ISO-2022 ESC %@ и ESC % G переключают кодировку ввода между ISO-8859-1 и UTF-8. Отображение SGR поддерживает стандартные и яркие цвета, 256-цветную палитру и полноцветные передний план и фон, а также полужирное, бледное, курсивное, подчёркнутое, инверсное и зачёркнутое начертание. Последовательности перемещения курсора, очистки строк и экрана, вставки, удаления и прокрутки обновляют буфер.

```go
func (t *Terminal) WriteImage(bitmap *Bitmap) error
```

WriteImage вставляет изображение в текущую позицию вывода и резервирует для него строки в буфере прокрутки, поэтому последующий текст продолжается под изображением.

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTerminal`, указав выше любое имя.
