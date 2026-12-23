---
title: "メッセージ"
description: "メッセージは、チャットの1回分のやり取りです。アバター、作成者、テキストを含む吹き出し、ステータス行、および「返信」などの小さなアクションで構成されます。ロールによって表示される側が決まり、システムメッセージは控えめな通知として表示されます。"
slug: "experimental/fluidui/reference/components/message"
sourcePath: "experimental/fluidui/reference/components/message.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-dark.webp?theme=dark" alt="3件のメッセージ：右側にユーザーのメッセージ、左側に既読ステータスと「返信」「コピー」アクションが付いた Riley からのメッセージ、そして Riley が参加したことを示すシステム通知" width="820" height="403">
<img src="/assets/fluidui/reference/message-light.webp?theme=light" alt="3件のメッセージ：右側にユーザーのメッセージ、左側に既読ステータスと「返信」「コピー」アクションが付いた Riley からのメッセージ、そして Riley が参加したことを示すシステム通知" width="820" height="403">
</figure>

## 例

これは、上の図を描画したコードです。`Element` を返すため、ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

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

ターミナルでこの API を読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessage` を実行します。
