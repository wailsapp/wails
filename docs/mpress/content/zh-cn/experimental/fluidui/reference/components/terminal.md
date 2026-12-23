---
title: "终端"
description: "终端可显示命令行程序的输出，包括颜色、光标移动和回滚缓冲区，并将用户的按键输入发送给你的代码。它不会启动进程：你需要将它连接到自己创建的伪终端。"
slug: "experimental/fluidui/reference/components/terminal"
sourcePath: "experimental/fluidui/reference/components/terminal.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/terminal-dark.webp?theme=dark" alt="终端上方有一个“运行测试”按钮；终端中显示绿色提示符、命令 go test、一行表示软件包测试通过的输出、一行红色的 FAIL，以及一个新的提示符" width="408" height="399">
<img src="/assets/fluidui/reference/terminal-light.webp?theme=light" alt="终端上方有一个“运行测试”按钮；终端中显示绿色提示符、命令 go test、一行表示软件包测试通过的输出、一行红色的 FAIL，以及一个新的提示符" width="408" height="399">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可以将其放在窗口树中任何接受该类型的位置。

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

NewTerminal 是一个可滚动终端。通过 Into 获取的\*Terminal 实现了 io.Writer，并可接受拆分到多次写入中的 ANSI 转义序列。Options.ID 会被 id 替换。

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

TerminalOptions 用于配置可滚动的原生终端。该组件渲染通过 Terminal.Write 写入的输出；它不会启动进程，也不拥有 PTY。所连接 PTY 的几何尺寸发生变化时，请调用 Resize。

### UI.AddTerminal

```go
func (ui *UI) AddTerminal(options TerminalOptions) (*Terminal, error)
```

AddTerminal 向保留模式 UI 添加一个可滚动终端。返回的组件实现了 io.Writer，可以接收任意数据块，包括拆分到连续多次 Write 调用中的 ANSI 转义序列。

### Terminal

```go
type Terminal struct {
	// contains filtered or unexported fields
}
```

Terminal 是一个保留模式 ANSI 终端组件。请从 UI goroutine 调用 Write 和 SendInput。重绘和活动主题变更后，其屏幕内容、光标位置和滚动偏移量仍会保留。

#### 方法

```go
func (t *Terminal) Clear() error
```

Clear 会清空回滚缓冲区并将光标移至原点，但不会更改光标的 SGR 样式；其行为与常见的 CSI 2J + home 终端序列一致。

```go
func (t *Terminal) CopySelection() bool
```

CopySelection 将选中的终端单元格复制到宿主系统剪贴板。如果没有非空选区或不支持剪贴板，则返回 false。

```go
func (t *Terminal) Resize(columns, rows int) error
```

Resize 会更改终端的单元格几何尺寸，同时保留可见文本。列数和行数必须为正数，且不得超出组件的内存上限。

```go
func (t *Terminal) Root() *Widget
```

Root 返回终端的滚动区域微件，用于组合和查找。

```go
func (t *Terminal) SendInput(data string) error
```

SendInput 将字节写入应用程序的输入处理程序。它适合用于转发粘贴内容、鼠标报告或其他并非按键事件的输入。

```go
func (t *Terminal) SendPaste(text string) error
```

当所连接的应用程序已启用括号粘贴终端模式时，SendPaste 会使用括号粘贴标记转发粘贴的文本。

```go
func (t *Terminal) SetFollowOutput(follow bool) error
```

SetFollowOutput 控制收到输出时是否让视图始终保持在末尾。

```go
func (t *Terminal) SetTheme(theme *TerminalTheme) error
```

SetTheme 会替换自定义调色板。传入 nil 可继承当前活动的 UI 主题。提供的值会被复制，因此调用方之后对其所做的修改不会影响终端。

```go
func (t *Terminal) Write(p []byte) (int, error)
```

Write 处理 UTF-8文本和 ANSI 控制序列。ISO-2022 ESC %@ 和 ESC % G 可在 ISO-8859-1与 UTF-8之间切换输入编码。SGR 显示属性支持标准色和亮色、256色及真彩色前景色/背景色，以及粗体、细体、斜体、下划线、反显和删除线。光标移动、行/屏幕擦除、插入/删除及滚动序列会更新缓冲区。

```go
func (t *Terminal) WriteImage(bitmap *Bitmap) error
```

WriteImage 在当前输出位置插入图像，并在回滚缓冲区中为其预留行，使后续文本从图像下方继续显示。

要在终端中阅读此 API，请使用上方任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTerminal`。
