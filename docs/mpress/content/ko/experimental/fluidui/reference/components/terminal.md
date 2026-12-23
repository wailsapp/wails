---
title: "터미널"
description: "터미널은 명령줄 프로그램의 출력을 색상, 커서 이동, 스크롤백과 함께 표시하고 사용자의 키 입력을 코드로 전송합니다. 프로세스를 시작하지는 않으며, 직접 만든 의사 터미널에 연결해야 합니다."
slug: "experimental/fluidui/reference/components/terminal"
sourcePath: "experimental/fluidui/reference/components/terminal.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/terminal-dark.webp?theme=dark" alt="터미널 위에 있는 테스트 실행 버튼. 터미널에는 녹색 프롬프트, go test 명령, 통과한 패키지 한 줄, 빨간색 FAIL이 있는 한 줄, 새 프롬프트가 표시되어 있음" width="408" height="399">
<img src="/assets/fluidui/reference/terminal-light.webp?theme=light" alt="터미널 위에 있는 테스트 실행 버튼. 터미널에는 녹색 프롬프트, go test 명령, 통과한 패키지 한 줄, 빨간색 FAIL이 있는 한 줄, 새 프롬프트가 표시되어 있음" width="408" height="399">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리에서 이를 받는 곳이라면 어디에나 넣을 수 있습니다.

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

NewTerminal은 스크롤 가능한 터미널입니다. Into로 접근하는 \*Terminal은 io.Writer를 구현하며 여러 쓰기 작업에 걸쳐 분할된 ANSI 이스케이프 시퀀스도 처리합니다. Options.ID는 id로 대체됩니다.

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

TerminalOptions는 스크롤 가능한 네이티브 터미널을 구성합니다. 이 컴포넌트는 Terminal.Write를 통해 기록된 출력을 렌더링하며, 프로세스를 실행하거나 PTY를 소유하지 않습니다. 연결된 PTY의 크기가 변경되면 Resize를 호출하세요.

### UI.AddTerminal

```go
func (ui *UI) AddTerminal(options TerminalOptions) (*Terminal, error)
```

AddTerminal은 유지형 UI에 스크롤 가능한 터미널을 추가합니다. 반환된 컴포넌트는 io.Writer를 구현하며, 연속된 Write 호출에 걸쳐 분할된 ANSI 이스케이프 시퀀스를 비롯해 임의의 청크를 받을 수 있습니다.

### Terminal

```go
type Terminal struct {
	// contains filtered or unexported fields
}
```

Terminal은 유지형 ANSI 터미널 컴포넌트입니다. UI 고루틴에서 Write와 SendInput을 호출하세요. 화면, 커서 위치, 스크롤 오프셋은 다시 그리거나 활성 테마를 변경해도 유지됩니다.

#### 메서드

```go
func (t *Terminal) Clear() error
```

Clear는 커서의 SGR 스타일을 변경하지 않고 스크롤백을 비우며 커서를 홈 위치로 이동합니다. 일반적인 CSI 2J + home 터미널 시퀀스와 동일하게 동작합니다.

```go
func (t *Terminal) CopySelection() bool
```

CopySelection은 선택한 터미널 셀을 호스트 클립보드에 복사합니다. 비어 있지 않은 선택 영역이 없거나 클립보드를 지원하지 않으면 false를 반환합니다.

```go
func (t *Terminal) Resize(columns, rows int) error
```

Resize는 표시 중인 텍스트를 유지하면서 터미널의 셀 크기를 변경합니다. 열과 행 수는 양수여야 하며 컴포넌트의 메모리 상한을 초과해서는 안 됩니다.

```go
func (t *Terminal) Root() *Widget
```

Root는 구성 및 조회에 사용할 터미널의 스크롤 영역 위젯을 반환합니다.

```go
func (t *Terminal) SendInput(data string) error
```

SendInput은 애플리케이션의 입력 핸들러에 바이트를 씁니다. 붙여넣기, 마우스 보고 또는 키 이벤트가 아닌 기타 입력을 전달할 때 유용합니다.

```go
func (t *Terminal) SendPaste(text string) error
```

연결된 애플리케이션에서 브래킷 붙여넣기 터미널 모드를 활성화한 경우 SendPaste는 브래킷 붙여넣기 마커를 사용하여 붙여넣은 텍스트를 전달합니다.

```go
func (t *Terminal) SetFollowOutput(follow bool) error
```

SetFollowOutput은 새 출력이 들어올 때 뷰를 끝부분에 유지할지 제어합니다.

```go
func (t *Terminal) SetTheme(theme *TerminalTheme) error
```

SetTheme은 사용자 지정 팔레트를 교체합니다. 활성 UI 테마를 상속하려면 nil을 전달하세요. 제공된 값은 복사되므로 이후 호출자가 값을 변경해도 터미널에는 영향을 주지 않습니다.

```go
func (t *Terminal) Write(p []byte) (int, error)
```

Write는 UTF-8 텍스트와 ANSI 제어 시퀀스를 처리합니다. ISO-2022 ESC %@와 ESC % G는 입력 인코딩을 ISO-8859-1과 UTF-8 사이에서 전환합니다. SGR 표현은 표준 및 밝은 색상, 256색과 트루컬러 전경색/배경색, 굵게, 흐리게, 기울임꼴, 밑줄, 반전, 취소선을 지원합니다. 커서 이동, 줄/화면 지우기, 삽입/삭제 및 스크롤 시퀀스는 버퍼를 갱신합니다.

```go
func (t *Terminal) WriteImage(bitmap *Bitmap) error
```

WriteImage는 현재 출력 위치에 이미지를 삽입하고 해당 이미지의 스크롤백 행을 확보하므로 이후 텍스트는 이미지 아래에서 이어집니다.

터미널에서 이 API를 읽으려면 위에 있는 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTerminal`을 실행하세요.
