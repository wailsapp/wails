---
title: "메시지"
description: "메시지는 채팅의 한 차례 대화로, 아바타, 작성자, 텍스트가 담긴 말풍선, 상태 표시줄, 답장과 같은 작은 작업으로 구성됩니다. 역할에 따라 메시지가 어느 쪽에 배치될지 결정되며, 시스템 메시지는 눈에 띄지 않는 알림으로 표시됩니다."
slug: "experimental/fluidui/reference/components/message"
sourcePath: "experimental/fluidui/reference/components/message.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-dark.webp?theme=dark" alt="메시지 세 개: 오른쪽의 사용자 메시지, 왼쪽의 Riley가 보낸 메시지(읽음 상태 및 답장과 복사 작업 포함), Riley가 참여했다는 시스템 알림" width="820" height="403">
<img src="/assets/fluidui/reference/message-light.webp?theme=light" alt="메시지 세 개: 오른쪽의 사용자 메시지, 왼쪽의 Riley가 보낸 메시지(읽음 상태 및 답장과 복사 작업 포함), Riley가 참여했다는 시스템 알림" width="820" height="403">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 배치할 수 있습니다.

```go
func messageExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewMessage("Can you review my pull request?", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
		fluidui.NewMessage("Sure. I left two comments on the parser.", fluidui.MessageProps{
			Author: "Riley", Initials: "RK", Status: "Seen 2:14 PM",
			Actions: []fluidui.MessageAction{{Label: "Reply"}, {Label: "Copy"}},
		}),
		fluidui.NewMessage("Riley joined the thread", fluidui.MessageProps{Role: fluidui.MessageSystem}))
}
```

## API

### NewMessage

```go
func NewMessage(text string, props MessageProps, children ...Element) Element
```

### MessageProps

```go
type MessageProps struct {
	Role                     MessageRole
	Author, Status, Initials string
	Avatar                   *Bitmap
	Bubble                   BubbleProps
	Actions                  []MessageAction
}
```

### MessageRole

```go
type MessageRole string
```

```go
const (
	MessageAssistant MessageRole = "assistant"
	MessageUser      MessageRole = "user"
	MessageSystem    MessageRole = "system"
)
```

### MessageAction

```go
type MessageAction struct {
	Label   string
	OnClick func()
}
```

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessage`을 실행하세요.
