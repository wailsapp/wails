---
title: "Terminal"
description: "A terminal shows the output of a command-line program, with colors, cursor movement and scrollback, and sends the user's keystrokes to your code. It does not start a process: you connect it to a pseudo-terminal of your own."
slug: "experimental/fluidui/reference/components/terminal"
sourcePath: "experimental/fluidui/reference/components/terminal.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/terminal-dark.webp?theme=dark" alt="A Run tests button above a terminal with a green prompt, the command go test, one passing package line and one line with FAIL in red, and a new prompt" width="408" height="399">
<img src="/assets/fluidui/reference/terminal-light.webp?theme=light" alt="A Run tests button above a terminal with a green prompt, the command go test, one passing package line and one line with FAIL in red, and a new prompt" width="408" height="399">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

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
	return fluidui.NewFlex("terminal-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("run", "Run tests", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: run}),
		fluidui.NewTerminal("shell", fluidui.TerminalOptions{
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
func NewTerminal(id string, options TerminalOptions) Element
```

NewTerminal is a scrolling terminal. Its \*Terminal, reached with Into, implements io.Writer and accepts ANSI escape sequences split across writes. Options.ID is replaced by id.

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

TerminalOptions configures a scrollable native terminal surface. The component renders output written through Terminal.Write; it does not launch a process or own a PTY. Call Resize when the connected PTY changes geometry.

### UI.AddTerminal

```go
func (ui *UI) AddTerminal(options TerminalOptions) (*Terminal, error)
```

AddTerminal adds a scrolling terminal to the retained UI. The returned component implements io.Writer and can receive arbitrary chunks, including ANSI escape sequences split across successive Write calls.

### Terminal

```go
type Terminal struct {
	// contains filtered or unexported fields
}
```

Terminal is a retained ANSI terminal component. Write and SendInput from the UI goroutine. Its screen, cursor position and scroll offset survive repaints and changes of the active theme.

#### Methods

```go
func (t *Terminal) Clear() error
```

Clear empties the scrollback and homes the cursor without changing its SGR style, matching the common CSI 2J + home terminal sequence.

```go
func (t *Terminal) CopySelection() bool
```

CopySelection copies the selected terminal cells to the host clipboard. It returns false when there is no non-empty selection or clipboard support.

```go
func (t *Terminal) Resize(columns, rows int) error
```

Resize changes the terminal's cell geometry while retaining visible text. Columns and rows must be positive and stay within the component's memory cap.

```go
func (t *Terminal) Root() *Widget
```

Root returns the terminal's scroll-area widget for composition and lookup.

```go
func (t *Terminal) SendInput(data string) error
```

SendInput writes bytes to the application's input handler. It is useful for forwarding paste, mouse reports or other input that is not a key event.

```go
func (t *Terminal) SendPaste(text string) error
```

SendPaste forwards pasted text using bracketed-paste markers when the connected application has enabled that terminal mode.

```go
func (t *Terminal) SetFollowOutput(follow bool) error
```

SetFollowOutput controls whether incoming output keeps the view at the tail.

```go
func (t *Terminal) SetTheme(theme *TerminalTheme) error
```

SetTheme replaces the custom palette. Pass nil to inherit the active UI theme. The supplied value is copied, so later caller mutations do not affect the terminal.

```go
func (t *Terminal) Write(p []byte) (int, error)
```

Write consumes UTF-8 text and ANSI control sequences. ISO-2022 ESC %@ and ESC % G switch the input encoding between ISO-8859-1 and UTF-8. SGR rendition supports standard and bright colors, 256-color and truecolor foreground/background, bold, faint, italic, underline, inverse and strike-through. Cursor movement, line/screen erasure, insert/delete and scrolling sequences update the buffer.

```go
func (t *Terminal) WriteImage(bitmap *Bitmap) error
```

WriteImage inserts an image at the current output position and reserves scrollback rows for it, so later text continues below the image.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTerminal`, with any name above.
