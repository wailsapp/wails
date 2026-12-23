---
title: "도구 호출"
description: "도구 호출은 에이전트 작업의 한 행으로, 도구 이름, 한 줄 요약, 상태로 구성됩니다. 이 행을 열면 입력과 출력이 표시되며, JSON, diff 또는 코드에 맞게 색상이 적용됩니다."
slug: "experimental/fluidui/reference/components/tool-call"
sourcePath: "experimental/fluidui/reference/components/tool-call.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tool-call-dark.webp?theme=dark" alt="네 개의 도구 호출 행: 완료된 Read, 색상이 적용된 diff가 펼쳐진 Edit, 실행 중인 Bash 행, 실패한 Bash 행" width="828" height="488">
<img src="/assets/fluidui/reference/tool-call-light.webp?theme=light" alt="네 개의 도구 호출 행: 완료된 Read, 색상이 적용된 diff가 펼쳐진 Edit, 실행 중인 Bash 행, 실패한 Bash 행" width="828" height="488">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 어느 위치에나 넣을 수 있습니다.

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

NewToolCall은 에이전트의 도구 호출 하나를 나타내는 행입니다. 닫혀 있을 때는 한 줄로 표시됩니다. 호출이 실행되는 동안에는 스피너가 표시되고 성공하거나 실패하면 체크 표시 또는 엑스 표시가 나타나며, 고정폭 글꼴의 도구 이름, 흐리게 표시된 요약, 펼침표가 이어집니다. 포인터, Enter, Space로 열면 입력과 출력이 읽기 전용 고정폭 블록에 표시되며, 제한된 높이를 넘으면 스크롤할 수 있습니다. 실패한 호출의 출력에는 오류 색상의 테두리가 표시됩니다. BindOpen은 행을 열고 닫으며, BindEnabled는 행을 비활성화합니다. Into를 사용하여 해당 \*ToolCall에 접근하세요:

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

ToolCallProps는 ToolCall을 구성합니다. Name은 Bash 또는 Edit 같은 도구 이름이며 필수입니다. Summary는 명령이나 파일처럼 이 호출을 설명하는 한 줄이며, 공간에 맞도록 잘립니다. Input과 Output은 행이 열려 있을 때 각각 텍스트가 있는 경우에만 표시되며, InputLanguage와 OutputLanguage에 따라 강조됩니다. 인수에는 syntax.JSON을, 편집 내용에는 syntax.Diff를 사용합니다. Open은 행이 열린 상태로 시작되게 합니다. OnOpenChange는 사용자가 행을 열거나 닫을 때 호출됩니다. Quiet는 호출이 많은 타임라인에서 닫힌 행의 카드를 제거하고 행과 호버 효과만 남깁니다. 행이 열려 있으면 Quiet 설정과 관계없이 테두리가 표시됩니다.

### ToolCallStatus

```go
type ToolCallStatus string
```

ToolCallStatus는 에이전트의 도구 호출이 현재 어느 단계에 있는지를 나타냅니다.

```go
const (
	ToolCallRunning   ToolCallStatus = "running"
	ToolCallSucceeded ToolCallStatus = "succeeded"
	ToolCallFailed    ToolCallStatus = "failed"
)
```

빈 상태는 ToolCallRunning입니다. 호출은 결과를 보고할 때까지 실행 중입니다.

### ToolCall

```go
type ToolCall struct {
	// contains filtered or unexported fields
}
```

ToolCall은 에이전트 타임라인의 도구 호출 하나로, 열면 입력된 내용과 출력된 내용을 보여 주는 간결한 행입니다.

#### 메서드

```go
func (c *ToolCall) Open() bool
```

Open은 행이 열려 있는지를 반환합니다.

```go
func (c *ToolCall) Output() string
```

Output은 호출의 출력을 반환합니다.

```go
func (c *ToolCall) Root() *Widget
```

Root는 행의 접을 수 있는 위젯을 반환합니다.

```go
func (c *ToolCall) SetOpen(open bool)
```

SetOpen은 사용자가 조작한 것처럼 행을 열거나 닫으므로 OnOpenChange가 호출됩니다.

```go
func (c *ToolCall) SetOutput(output string)
```

SetOutput은 결과가 스트리밍되는 동안 출력을 교체하며, 텍스트가 생기면 표시됩니다. 이때 독자의 스크롤 위치는 유지됩니다.

```go
func (c *ToolCall) SetStatus(status ToolCallStatus)
```

SetStatus는 상태 아이콘과 접근성 이름을 변경합니다. 알 수 없는 상태는 무시됩니다.

```go
func (c *ToolCall) SetSummary(summary string)
```

SetSummary는 호출이 완료된 뒤의 "3개 파일 변경됨"과 같은 한 줄 요약으로 교체합니다.

```go
func (c *ToolCall) Status() ToolCallStatus
```

Status는 호출이 현재 어느 단계에 있는지를 반환합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToolCall`을 실행하세요.
