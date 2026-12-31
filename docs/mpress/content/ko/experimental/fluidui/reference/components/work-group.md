---
title: "작업 그룹"
description: "작업 그룹은 도구 호출의 연속 실행을 실행한 명령 2개 및 읽은 파일 2개와 같은 한 줄로 접고, 펼치면 해당 항목을 표시합니다. 작업이 실행되는 동안에는 이 줄에 반짝이는 효과가 나타납니다."
slug: "experimental/fluidui/reference/components/work-group"
sourcePath: "experimental/fluidui/reference/components/work-group.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/work-group-dark.webp?theme=dark" alt="실행한 명령 2개 및 읽은 파일 2개라고 표시된 접힌 작업 그룹과, 그 아래에서 완료된 Read 및 실행 중인 go test를 보여 주는 펼쳐진 실행 중 그룹" width="794" height="222">
<img src="/assets/fluidui/reference/work-group-light.webp?theme=light" alt="실행한 명령 2개 및 읽은 파일 2개라고 표시된 접힌 작업 그룹과, 그 아래에서 완료된 Read 및 실행 중인 go test를 보여 주는 펼쳐진 실행 중 그룹" width="794" height="222">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리가 이를 받는 곳이라면 어디에나 배치할 수 있습니다.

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

NewWorkGroup은 ToolCall 행과 같은 에이전트의 단계인 항목들을 한 줄 요약과 펼침표 아래에 접어 둡니다. 포인터, Enter 또는 Space로 열어 항목 목록을 표시할 수 있습니다. 항목이 하나뿐인 그룹에는 접을 내용이 없으므로 해당 항목만 표시하며, 두 번째 항목이 추가되면 요약 줄이 나타납니다. Append는 에이전트가 작업하는 동안 항목을 추가합니다. Into를 사용하여 해당 \*WorkGroup에 접근합니다:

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

WorkGroupProps는 WorkGroup을 구성합니다. Summary는 접힌 항목을 대표하는 줄입니다. 완료된 후에는 "실행한 명령 3개 및 읽은 파일 2개"와 같이 표시되고, Active 상태에서는 "Running go test"와 같이 진행 중인 단계를 표시합니다. Active는 요약 위로 반짝이는 효과가 지나가게 합니다. Failed는 최신 단계가 실패한 그룹의 요약을 오류로 표시합니다. Open은 그룹을 펼쳐진 상태로 시작합니다. OnOpenChange는 사용자가 그룹을 열거나 닫을 때 호출됩니다.

### WorkGroup

```go
type WorkGroup struct {
	// contains filtered or unexported fields
}
```

WorkGroup은 일반적으로 ToolCall 행으로 표시되는 에이전트의 연속 단계를 눈에 띄지 않는 한 줄 아래에 접어, 긴 실행 과정을 몇 문장처럼 읽을 수 있게 합니다.

#### 메서드

```go
func (g *WorkGroup) Active() bool
```

Active는 그룹이 진행 중인 작업을 표시하는지 알려 줍니다.

```go
func (g *WorkGroup) Append(entries ...Element) error
```

Append는 에이전트가 단계를 더 수행할 때 그룹 끝에 항목을 추가합니다.

```go
func (g *WorkGroup) Len() int
```

Len은 그룹에 포함된 항목 수를 알려 줍니다.

```go
func (g *WorkGroup) Open() bool
```

Open은 그룹이 항목 목록을 표시하는지 알려 줍니다. 항목이 하나뿐인 그룹은 항상 해당 항목을 표시합니다.

```go
func (g *WorkGroup) Root() *Widget
```

Root는 그룹의 접을 수 있는 위젯을 반환합니다.

```go
func (g *WorkGroup) SetActive(active bool)
```

SetActive는 요약의 반짝이는 효과를 시작하거나 중지합니다. 비활성 그룹은 프레임을 요청하지 않습니다.

```go
func (g *WorkGroup) SetFailed(failed bool)
```

SetFailed는 요약을 오류로 표시하거나 원래 상태로 되돌립니다.

```go
func (g *WorkGroup) SetOpen(open bool)
```

SetOpen은 사용자가 조작한 것처럼 그룹을 열거나 닫으므로 OnOpenChange가 호출됩니다.

```go
func (g *WorkGroup) SetSummary(summary string)
```

SetSummary는 요약 줄을 교체합니다.

```go
func (g *WorkGroup) Summary() string
```

Summary는 접힌 항목을 대표하는 줄을 반환합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewWorkGroup`을 실행합니다.
