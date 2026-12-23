---
title: "대화"
description: "대화는 누가 무엇을 말했는지 나타내는 일반 턴 데이터와 아바타, 상태, 작업, 어시스턴트가 실행한 도구 행으로 채팅 기록을 표시합니다. 대화는 스크롤할 수 있으며, 메시지가 도착해도 현재 위치를 유지하고 최신 메시지를 따라갑니다."
slug: "experimental/fluidui/reference/components/conversation"
sourcePath: "experimental/fluidui/reference/components/conversation.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/conversation-dark.webp?theme=dark" alt="사용자와 어시스턴트의 채팅: 사용자 메시지 두 개와 어시스턴트 답변이 있으며, 완료로 표시된 Read config.go 행과 실행 중으로 표시된 Run go test 행이 포함됨" width="783" height="439">
<img src="/assets/fluidui/reference/conversation-light.webp?theme=light" alt="사용자와 어시스턴트의 채팅: 사용자 메시지 두 개와 어시스턴트 답변이 있으며, 완료로 표시된 Read config.go 행과 실행 중으로 표시된 Run go test 행이 포함됨" width="783" height="439">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이면 어디에든 배치할 수 있습니다.

```go
func conversationExample() fluidui.Element {
	return fluidui.NewConversation(fluidui.ConversationOptions{
		Label:   "Support chat",
		Follow:  true,
		Padding: fluidui.AllEdges(12),
		Flex:    &fluidui.FlexStyle{Height: fluidui.Px(300)},
		Messages: []fluidui.ConversationMessage{
			{ID: "q1", Role: fluidui.MessageUser, Initials: "ME", Text: "Why does the config ignore my defaults?"},
			{ID: "a1", Role: fluidui.MessageAssistant, Initials: "AI", Text: "It reads the file before the defaults are applied, so an empty value wins. I'll check the loader.",
				// Activities are the tool rows an assistant turn shows under its text.
				Activities: []fluidui.ConversationActivity{
					{Label: "Read config.go", Detail: "pkg/config", Status: fluidui.ConversationActivityComplete},
					{Label: "Run go test", Detail: "./pkg/config/...", Status: fluidui.ConversationActivityRunning},
				}},
			{ID: "q2", Role: fluidui.MessageUser, Initials: "ME", Text: "Thanks, please fix it."},
		},
	})
}
```

## API

### NewConversation

```go
func NewConversation(options ConversationOptions) Element
```

NewConversation은 작성자, 아바타, 상태 및 활동이 포함된 턴으로 구성된 메시지 기록입니다. 독자가 다른 위치로 스크롤하지 않는 한 새 메시지를 따라갑니다. 무엇이든 빌드하기 전에 모든 메시지 데이터를 검사합니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*Conversation에 접근할 수 있습니다.

### ConversationOptions

```go
type ConversationOptions struct {
	ID, Parent    string
	Bounds        Rect
	Flex          *FlexStyle
	Gap           float64
	Padding       Edges
	Follow        bool
	TailThreshold float64
	Label         string
	Messages      []ConversationMessage
	OnChange      func(MessageScrollerState)
}
```

ConversationOptions는 세로 방향의 대화 기록을 구성합니다. 스크롤 위치 유지, 따라가기 동작 및 앵커링에는 네이티브 MessageScroller를 재사용합니다. Label이 비어 있으면 "Conversation"을 사용합니다.

### ConversationMessage

```go
type ConversationMessage struct {
	ID                   string
	Role                 MessageRole
	Text, Author, Status string
	Initials             string
	Avatar               *Bitmap
	Bubble               BubbleProps
	Actions              []MessageAction
	Activities           []ConversationActivity
}
```

ConversationMessage는 애플리케이션이 소유하는 턴 데이터입니다. 대화가 마운트되거나 메시지가 추가될 때 유지형 NewMessage 위젯으로 변환됩니다. 컴포넌트 자체는 전송 계층, 기록 또는 실행 모델을 소유하지 않습니다.

생성되는 위젯 ID는 다음과 같습니다.

  - 턴: Message.ID
  - 네이티브 메시지: Message.ID + "::message"
  - 각 활동 행: ConversationActivity.ID 또는 Message.ID + "::activity:\<index>"

### ConversationActivity

```go
type ConversationActivity struct {
	ID, Label, Detail string
	Status            ConversationActivityStatus
}
```

ConversationActivity는 메시지에 선택적으로 첨부되는 하나의 활동 또는 도구 행입니다. Label은 기본 줄이고 Detail은 보조 텍스트입니다. ID는 선택 사항이며, 생성된 행은 "\<message-id>::activity:\<index>"를 사용합니다.

### UI.AddConversation

```go
func (ui *UI) AddConversation(options ConversationOptions) (*Conversation, error)
```

AddConversation은 NewConversation 및 AddTree와 같은 방식으로 UI에 대화를 추가합니다.

### Conversation

```go
type Conversation struct {
	// contains filtered or unexported fields
}
```

Conversation은 마운트된 대화입니다. 데이터의 소유권은 계속 애플리케이션에 있으며, 호출자는 ConversationMessage 값을 Append와 Prepend에 전달합니다.

#### 메서드

```go
func (c *Conversation) Append(messages ...ConversationMessage) error
```

Append는 애플리케이션 메시지를 기록 끝에 추가합니다.

```go
func (c *Conversation) JumpToLatest()
```

JumpToLatest는 따라가기를 활성화하고 최신 메시지로 이동합니다.

```go
func (c *Conversation) Prepend(messages ...ConversationMessage) error
```

Prepend는 애플리케이션 메시지를 기록 시작 부분에 추가합니다.

```go
func (c *Conversation) Root() *Widget
```

Root는 유지형 스크롤러 루트를 반환합니다.

```go
func (c *Conversation) ScrollToMessage(messageID string) error
```

ScrollToMessage는 메시지 턴을 뷰포트 상단에 맞춥니다.

```go
func (c *Conversation) SetFollow(enabled bool)
```

SetFollow는 새 메시지 자동 따라가기를 활성화하거나 비활성화합니다.

```go
func (c *Conversation) State() MessageScrollerState
```

State는 네이티브 스크롤러의 현재 기록 및 따라가기 상태를 보고합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewConversation`을 실행합니다.
