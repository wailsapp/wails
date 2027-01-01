---
title: "終端機"
description: "終端機會顯示命令列程式的輸出，包括色彩、游標移動和回捲內容，並將使用者的按鍵輸入傳送至您的程式碼。它不會啟動處理程序；您必須將它連接至自己的虛擬終端機。"
slug: "experimental/fluidui/reference/components/terminal"
sourcePath: "experimental/fluidui/reference/components/terminal.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/terminal-dark.webp?theme=dark" alt="終端機上方有一個「執行測試」按鈕；終端機中顯示綠色提示字元、go test 命令、一行通過測試的套件資訊、一行紅色的 FAIL，以及新的提示字元" width="408" height="399">
<img src="/assets/fluidui/reference/terminal-light.webp?theme=light" alt="終端機上方有一個「執行測試」按鈕；終端機中顯示綠色提示字元、go test 命令、一行通過測試的套件資訊、一行紅色的 FAIL，以及新的提示字元" width="408" height="399">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹接受此類項目的任何位置。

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

NewTerminal 是可捲動的終端機。透過 Into 取得的\*Terminal 會實作 io.Writer，並接受分散在多次寫入中的 ANSI 跳脫序列。Options.ID 會由 id 取代。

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

TerminalOptions 用於設定可捲動的原生終端機。此元件會呈現透過 Terminal.Write 寫入的輸出；它不會啟動處理程序，也不會擁有 PTY。連接的 PTY 幾何尺寸變更時，請呼叫 Resize。

### UI.AddTerminal

```go
func (ui *UI) AddTerminal(options TerminalOptions) (*Terminal, error)
```

AddTerminal 會將可捲動的終端機新增至保留模式 UI。傳回的元件會實作 io.Writer，且可接收任意分塊的資料，包括分散在連續 Write 呼叫中的 ANSI 跳脫序列。

### Terminal

```go
type Terminal struct {
	// contains filtered or unexported fields
}
```

Terminal 是保留模式的 ANSI 終端機元件。請從 UI goroutine 呼叫 Write 和 SendInput。重新繪製或變更使用中的佈景主題後，其畫面、游標位置和捲動偏移量仍會保留。

#### 方法

```go
func (t *Terminal) Clear() error
```

Clear 會清空回捲內容，並將游標移至起始位置，而不變更其 SGR 樣式；其行為與常見的 CSI 2J + home 終端機序列一致。

```go
func (t *Terminal) CopySelection() bool
```

CopySelection 會將選取的終端機儲存格複製到主機剪貼簿。沒有非空白選取範圍或不支援剪貼簿時，它會傳回 false。

```go
func (t *Terminal) Resize(columns, rows int) error
```

Resize 會變更終端機的儲存格幾何尺寸，同時保留可見文字。欄數和列數必須為正數，且不得超出元件的記憶體上限。

```go
func (t *Terminal) Root() *Widget
```

Root 會傳回終端機的捲動區域小工具，以供組合及查詢。

```go
func (t *Terminal) SendInput(data string) error
```

SendInput 會將位元組寫入應用程式的輸入處理常式。它適合用來轉送貼上內容、滑鼠回報或其他非按鍵事件的輸入。

```go
func (t *Terminal) SendPaste(text string) error
```

當連接的應用程式已啟用括號貼上終端機模式時，SendPaste 會使用括號貼上標記轉送貼上的文字。

```go
func (t *Terminal) SetFollowOutput(follow bool) error
```

SetFollowOutput 控制收到輸出時，檢視是否持續停留在末端。

```go
func (t *Terminal) SetTheme(theme *TerminalTheme) error
```

SetTheme 會取代自訂調色盤。傳入 nil 可繼承使用中的 UI 佈景主題。提供的值會被複製，因此呼叫端之後的修改不會影響終端機。

```go
func (t *Terminal) Write(p []byte) (int, error)
```

Write 會處理 UTF-8文字和 ANSI 控制序列。ISO-2022 ESC %@ 和 ESC % G 會在 ISO-8859-1與 UTF-8之間切換輸入編碼。SGR 顯示效果支援標準色彩和高亮色彩、256色及全彩前景／背景，以及粗體、淡化、斜體、底線、反相和刪除線。游標移動、清除行／畫面、插入／刪除及捲動序列會更新緩衝區。

```go
func (t *Terminal) WriteImage(bitmap *Bitmap) error
```

WriteImage 會在目前的輸出位置插入影像，並為其保留回捲列，讓後續文字接續顯示在影像下方。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTerminal`。
