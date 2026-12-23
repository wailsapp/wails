---
title: "訊息"
description: "一則訊息代表聊天中的一輪對話：包含頭像、作者、顯示文字的對話框、狀態列，以及回覆等小型操作。角色會決定訊息顯示在哪一側，而系統訊息則是不醒目的通知。"
slug: "experimental/fluidui/reference/components/message"
sourcePath: "experimental/fluidui/reference/components/message.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-dark.webp?theme=dark" alt="三則訊息：右側是一則使用者訊息；左側是一則 Riley 傳送的訊息，帶有「已讀」狀態以及「回覆」和「複製」操作；另有一則通知 Riley 已加入的系統訊息" width="820" height="403">
<img src="/assets/fluidui/reference/message-light.webp?theme=light" alt="三則訊息：右側是一則使用者訊息；左側是一則 Riley 傳送的訊息，帶有「已讀」狀態以及「回覆」和「複製」操作；另有一則通知 Riley 已加入的系統訊息" width="820" height="403">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回一個`Element`，你可以將其放在視窗樹中任何接受此類項目的位置。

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

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessage`。
