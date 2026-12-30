---
title: "对话"
description: "对话根据普通的轮次数据展示聊天历史记录：谁说了什么，以及对应的头像、状态、操作和助手运行的工具行。它支持滚动，会在消息到达时保持当前位置，并跟随最新消息。"
slug: "experimental/fluidui/reference/components/conversation"
sourcePath: "experimental/fluidui/reference/components/conversation.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/conversation-dark.webp?theme=dark" alt="用户与助手之间的聊天：两条用户消息和一条助手回复，其中 Read config.go 行标记为已完成，Run go test 行标记为运行中" width="783" height="439">
<img src="/assets/fluidui/reference/conversation-light.webp?theme=light" alt="用户与助手之间的聊天：两条用户消息和一条助手回复，其中 Read config.go 行标记为已完成，Run go test 行标记为运行中" width="783" height="439">
</figure>

## 示例

这是绘制上图的代码。它返回一个`Element`，可以放在窗口树中任何接受该类型的位置。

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

NewConversation 是一份消息历史记录：包含各轮次的作者、头像、状态和活动。除非读者已滚动离开最新位置，否则它会跟随新消息。在构建任何内容之前，系统会检查所有消息数据。Options.ID 会被 id 替换。使用 Into 可访问其\*Conversation。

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

ConversationOptions 用于配置垂直对话历史记录。它复用原生 MessageScroller，以实现保留滚动位置、跟随行为和锚定。Label 为空时使用“Conversation”。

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

ConversationMessage 是由应用程序所有的轮次数据。在对话挂载或追加消息时，它会转换为保留式 NewMessage 组件；该组件本身不拥有传输层、历史记录或执行模型。

生成的组件 ID 如下：

  - 轮次：Message.ID
  - 原生消息：Message.ID + "::message"
  - 每个活动行：ConversationActivity.ID，或 Message.ID + "::activity:\<index>"

### ConversationActivity

```go
type ConversationActivity struct {
	ID, Label, Detail string
	Status            ConversationActivityStatus
}
```

ConversationActivity 是附加到消息上的一个可选活动行或工具行。Label 是主文本行，Detail 是次要文本。ID 可选；生成的行使用“\<message-id>::activity:\<index>”。

### UI.AddConversation

```go
func (ui *UI) AddConversation(options ConversationOptions) (*Conversation, error)
```

AddConversation 将对话添加到 UI，其行为与 NewConversation 和 AddTree 相同。

### Conversation

```go
type Conversation struct {
	// contains filtered or unexported fields
}
```

Conversation 是已挂载的对话。其数据仍由应用程序所有；调用方将 ConversationMessage 值传给 Append 和 Prepend。

#### 方法

```go
func (c *Conversation) Append(messages ...ConversationMessage) error
```

Append 在历史记录末尾添加应用程序消息。

```go
func (c *Conversation) JumpToLatest()
```

JumpToLatest 启用跟随，并移动到最新消息。

```go
func (c *Conversation) Prepend(messages ...ConversationMessage) error
```

Prepend 在历史记录开头添加应用程序消息。

```go
func (c *Conversation) Root() *Widget
```

Root 返回保留式滚动器的根节点。

```go
func (c *Conversation) ScrollToMessage(messageID string) error
```

ScrollToMessage 将某一消息轮次与视口顶部对齐。

```go
func (c *Conversation) SetFollow(enabled bool)
```

SetFollow 启用或禁用自动跟随新消息。

```go
func (c *Conversation) State() MessageScrollerState
```

State 报告原生滚动器当前的历史记录状态和跟随状态。

要在终端中阅读此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewConversation`。
