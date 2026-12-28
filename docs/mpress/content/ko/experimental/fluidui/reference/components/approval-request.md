---
title: "승인 요청"
description: "승인 요청은 명령 실행, 파일 변경 또는 권한 사용 등 에이전트가 수행하려는 작업을 허용할지 사용자에게 묻습니다. 전체 세부 정보와 이유를 표시하고 거부, 승인 및 메뉴의 ‘이 세션에서 항상 허용’ 옵션을 제공합니다."
slug: "experimental/fluidui/reference/components/approval-request"
sourcePath: "experimental/fluidui/reference/components/approval-request.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/approval-request-dark.webp?theme=dark" alt="명령에 대한 승인 카드로, 고정폭 글꼴의 go test 명령과 이유, 거부 및 승인 버튼과 더 보기 메뉴가 있는 ‘승인 대기 중’ 줄을 표시하며 그 아래에 상태 줄이 있음" width="828" height="217">
<img src="/assets/fluidui/reference/approval-request-light.webp?theme=light" alt="명령에 대한 승인 카드로, 고정폭 글꼴의 go test 명령과 이유, 거부 및 승인 버튼과 더 보기 메뉴가 있는 ‘승인 대기 중’ 줄을 표시하며 그 아래에 상태 줄이 있음" width="828" height="217">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 이를 받는 창 트리의 어느 위치에든 배치할 수 있습니다.

```go
func approvalRequestExample() fluidui.Element {
	status := fluidui.NewText("Waiting for a decision", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
			Kind:           fluidui.ApprovalCommand,
			Detail:         "go test ./pkg/config/... -run TestParseConfig -count=1",
			DetailLanguage: syntax.Shell,
			Reason:         "Run the config tests after the change",
			OnDecide:       func(value string) { status.Widget.Text = "Decision: " + value },
		}),
		status)
}
```

## API

### NewApprovalRequest

```go
func NewApprovalRequest(props ApprovalRequestProps) Element
```

NewApprovalRequest는 에이전트의 타임라인에서 사용자에게 작업 허용을 요청하는 카드입니다. 종류를 나타내는 아이콘 옆에 Detail이 표시됩니다. Detail은 줄바꿈되며 제한된 높이를 넘으면 스크롤할 수 있고 선택 및 복사도 가능합니다. 그다음 App과 Reason이 나오고, 답변이 작은 버튼으로 배치된 ‘승인 대기 중’ 상태 줄이 표시됩니다. 옅은 경고 색조로 주변의 도구 호출과 구분됩니다.

포인터, Enter 또는 Space로 답변을 선택하면 요청이 처리 중 상태가 되어 중복으로 답변할 수 없으며 OnDecide가 호출됩니다. 에이전트가 답변을 받으면 SetDecision이 카드를 확정합니다. 버튼은 사라지고 상태 줄에는 ‘승인됨’과 같은 결과가 표시됩니다. 답변 전송에 실패하면 SetBusy(false)를 사용해 사용자가 다시 선택할 수 있게 합니다. Into를 사용하면 해당 \*ApprovalRequest에 접근할 수 있습니다:

	var request *fluidui.ApprovalRequest
	fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
		Kind: fluidui.ApprovalCommand, Detail: "rm -rf ./build", DetailLanguage: syntax.Shell,
		Reason: "Clean the build folder before rebuilding",
		OnDecide: func(value string) {
			go func() {
				err := agent.Respond(id, value)
				view.Post(func() { // back on the UI thread
					if err != nil {
						request.SetBusy(false)
						return
					}
					request.SetDecision(value, "")
				})
			}()
		},
	}).Into(&request)

### ApprovalRequestProps

```go
type ApprovalRequestProps struct {
	Kind           ApprovalKind
	Detail         string
	DetailLanguage syntax.Language
	App, Reason    string
	Options        []ApprovalOption
	OnDecide       func(value string)
}
```

ApprovalRequestProps는 ApprovalRequest를 구성합니다. Detail은 에이전트가 수행하려는 작업, 즉 명령, 경로 또는 요청입니다. 전체 내용이 고정폭 글꼴로 표시되며, 명령에 syntax.Shell을 사용하는 경우처럼 DetailLanguage에 따라 강조 표시됩니다. App은 요청하는 프로그램이나 도구의 이름이고 Reason은 에이전트의 설명이며, 각각 설정된 경우에만 표시됩니다. Options가 nil이면 답변으로 거부, ‘이 세션에서 항상 허용’, 승인이 제공됩니다. OnDecide는 사용자가 선택한 답변의 Value를 받습니다.

### ApprovalKind

```go
type ApprovalKind string
```

ApprovalKind는 에이전트가 권한을 요청하는 대상입니다. 요청의 아이콘과 보조 기술에 제공되는 이름을 결정합니다.

```go
const (
	// ApprovalCommand asks to run a command. Its Detail is the command line.
	ApprovalCommand ApprovalKind = "command"
	// ApprovalFileChange asks to write a file. Its Detail is the path or a patch.
	ApprovalFileChange ApprovalKind = "file-change"
	// ApprovalFileRead asks to read a file. Its Detail is the path.
	ApprovalFileRead ApprovalKind = "file-read"
	// ApprovalPermission asks for anything else, such as access to a tool.
	ApprovalPermission ApprovalKind = "permission"
)
```

빈 종류는 일반 요청인 ApprovalPermission입니다.

### ApprovalOption

```go
type ApprovalOption struct {
	Value, Label string
	Primary      bool
	Warning      string
}
```

ApprovalOption은 ApprovalRequest에 대한 하나의 답변입니다. Value는 OnDecide가 받는 값이고 Label은 사용자에게 표시되는 텍스트입니다. 둘 다 필수이며 각 Value는 한 번씩만 사용됩니다. Primary는 대부분의 사용자가 선택하는 답변(일반적으로 승인)을 표시합니다. 이 답변은 기본 버튼으로 그려지며, 기본 옵션은 최대 하나만 지정할 수 있습니다. Warning은 ‘종료할 때까지 모든 명령을 허용합니다’와 같은 위험을 설명합니다. 해당 옵션에는 경고 기호가 표시되고, 이 텍스트가 도구 설명과 접근성 설명으로 사용됩니다.

Value가 "decline", "deny", "reject" 또는 "cancel"인 옵션은 거부입니다. 거부 옵션과 기본 옵션은 요청의 상태 줄에 버튼으로 표시되며, 옵션이 두 개보다 많으면 나머지는 더 보기 아래에 나열됩니다. 거부된 요청은 십자 표시와 함께 확정됩니다.

### ApprovalRequest

```go
type ApprovalRequest struct {
	// contains filtered or unexported fields
}
```

ApprovalRequest는 에이전트가 타임라인 내에서 권한을 요청하는 항목으로, 수행하려는 작업과 사용자가 선택할 수 있는 답변을 표시합니다.

#### 메서드

```go
func (a *ApprovalRequest) Busy() bool
```

Busy는 답변이 전송 중인지 보고하며, 이때 버튼은 비활성화됩니다.

```go
func (a *ApprovalRequest) Decision() string
```

Decision은 요청이 확정된 값을 반환하며, 대기 중에는 ""을 반환합니다.

```go
func (a *ApprovalRequest) Kind() ApprovalKind
```

Kind는 요청이 어떤 대상에 대한 권한을 묻는지 반환합니다.

```go
func (a *ApprovalRequest) Root() *Widget
```

Root는 요청의 카드를 반환합니다.

```go
func (a *ApprovalRequest) SetBusy(busy bool)
```

SetBusy는 답변이 전송되는 동안 답변 선택을 비활성화하고 방패 대신 스피너를 표시합니다. 항목을 선택하면 요청이 스스로 처리 중 상태가 됩니다. 답변 전송에 실패한 경우 SetBusy(false)를 사용하면 사용자가 다시 선택할 수 있습니다.

```go
func (a *ApprovalRequest) SetDecision(value, label string)
```

SetDecision은 답변으로 요청을 확정합니다. 버튼은 사라지고 상태 줄에는 체크 표시 옆에 label이 표시되며, 거부인 경우에는 십자 표시 옆에 표시됩니다(ApprovalOption 참조). label이 비어 있으면 기본 답변에 대해 ‘승인됨’, ‘거부됨’ 또는 ‘이 세션에서 항상 허용됨’이 표시되고, 그 외에는 선택한 옵션의 Label이 표시됩니다. 이 요청에서 직접 답변했을 필요는 없습니다. 작성기에서 제공한 답변이나 기록에서 복원한 답변도 같은 방식으로 요청을 확정합니다. SetDecision("", "")은 요청을 다시 대기 상태로 되돌립니다. 사라지는 버튼에 키보드 포커스가 있으면 포커스가 세부 정보로 이동합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용해 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewApprovalRequest`을 실행합니다.
