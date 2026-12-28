---
title: "ターミナル"
description: "ターミナルは、色、カーソル移動、スクロールバックを含むコマンドラインプログラムの出力を表示し、ユーザーのキー入力をコードに送信します。ターミナル自体はプロセスを起動しません。独自に用意した擬似端末へ接続して使用します。"
slug: "experimental/fluidui/reference/components/terminal"
sourcePath: "experimental/fluidui/reference/components/terminal.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/terminal-dark.webp?theme=dark" alt="ターミナルの上にある「テストを実行」ボタン。ターミナルには、緑色のプロンプト、go test コマンド、成功したパッケージを示す1行、赤色の FAIL を含む1行、新しいプロンプトが表示されている" width="408" height="399">
<img src="/assets/fluidui/reference/terminal-light.webp?theme=light" alt="ターミナルの上にある「テストを実行」ボタン。ターミナルには、緑色のプロンプト、go test コマンド、成功したパッケージを示す1行、赤色の FAIL を含む1行、新しいプロンプトが表示されている" width="408" height="399">
</figure>

## 例

これは、上の画像を描画したコードです。`Element` を返すため、ウィンドウのツリーがそれを受け取る任意の場所に配置できます。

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

NewTerminal はスクロール可能なターミナルです。Into で取得できる \*Terminal は io.Writer を実装し、複数回の書き込みにまたがって分割された ANSI エスケープシーケンスを受け付けます。Options.ID は id に置き換えられます。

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

TerminalOptions は、スクロール可能なネイティブターミナルを設定します。このコンポーネントは Terminal.Write で書き込まれた出力をレンダリングしますが、プロセスを起動したり、PTY を所有したりはしません。接続先の PTY のジオメトリが変わったときは、Resize を呼び出してください。

### UI.AddTerminal

```go
func (ui *UI) AddTerminal(options TerminalOptions) (*Terminal, error)
```

AddTerminal は、保持型 UI にスクロール可能なターミナルを追加します。返されるコンポーネントは io.Writer を実装し、連続する Write 呼び出しにまたがって分割された ANSI エスケープシーケンスを含む、任意のチャンクを受け取れます。

### Terminal

```go
type Terminal struct {
	// contains filtered or unexported fields
}
```

Terminal は、保持型の ANSI ターミナルコンポーネントです。UI ゴルーチンから Write と SendInput を呼び出してください。画面、カーソル位置、スクロールオフセットは、再描画やアクティブテーマの変更後も維持されます。

#### メソッド

```go
func (t *Terminal) Clear() error
```

Clear は、一般的な CSI 2J + home ターミナルシーケンスと同様に、カーソルの SGR スタイルを変更せずにスクロールバックを空にし、カーソルをホーム位置へ移動します。

```go
func (t *Terminal) CopySelection() bool
```

CopySelection は、選択されたターミナルセルをホストのクリップボードへコピーします。空でない選択範囲が存在しない場合、またはクリップボードがサポートされていない場合は false を返します。

```go
func (t *Terminal) Resize(columns, rows int) error
```

Resize は、表示中のテキストを保持したまま、ターミナルのセルジオメトリを変更します。列数と行数は正の値で、コンポーネントのメモリ上限内に収まる必要があります。

```go
func (t *Terminal) Root() *Widget
```

Root は、合成や検索に使用するターミナルのスクロール領域ウィジェットを返します。

```go
func (t *Terminal) SendInput(data string) error
```

SendInput は、アプリケーションの入力ハンドラーへバイト列を書き込みます。貼り付け、マウスレポートなど、キーイベントではない入力を転送する場合に役立ちます。

```go
func (t *Terminal) SendPaste(text string) error
```

SendPaste は、接続先のアプリケーションでブラケットペーストモードが有効になっている場合、ブラケットペーストマーカーを使用して貼り付けられたテキストを転送します。

```go
func (t *Terminal) SetFollowOutput(follow bool) error
```

SetFollowOutput は、出力を受信したときに表示を末尾へ追従させるかどうかを制御します。

```go
func (t *Terminal) SetTheme(theme *TerminalTheme) error
```

SetTheme はカスタムパレットを置き換えます。アクティブな UI テーマを継承するには nil を渡します。渡された値はコピーされるため、その後呼び出し元が変更してもターミナルには影響しません。

```go
func (t *Terminal) Write(p []byte) (int, error)
```

Write は UTF-8 テキストと ANSI 制御シーケンスを処理します。ISO-2022 ESC %@ と ESC % G は、入力エンコーディングを ISO-8859-1 と UTF-8 の間で切り替えます。SGR 表現では、標準色と明色、256 色、前景色と背景色のトゥルーカラー、太字、淡色、斜体、下線、反転、取り消し線をサポートします。カーソル移動、行および画面の消去、挿入と削除、スクロールの各シーケンスによってバッファが更新されます。

```go
func (t *Terminal) WriteImage(bitmap *Bitmap) error
```

WriteImage は現在の出力位置に画像を挿入し、その画像用のスクロールバック行を確保します。これにより、後続のテキストは画像の下に続きます。

この API をターミナルで読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTerminal` を実行します。
