---
title: "消息滚动器"
description: "消息滚动器将任意元素保留为可滚动的历史记录，因此聊天中可以混合显示消息、标记和 Markdown 回复。前置添加较早的消息时，它会保持读者当前的阅读位置；追加消息时，它会跟随最新消息。"
slug: "experimental/fluidui/reference/components/message-scroller"
sourcePath: "experimental/fluidui/reference/components/message-scroller.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-scroller-dark.webp?theme=dark" alt="一段可滚动的历史记录，先显示“今天”标记，随后交替显示来自用户和 CI 的消息，右侧带有滚动条" width="810" height="526">
<img src="/assets/fluidui/reference/message-scroller-light.webp?theme=light" alt="一段可滚动的历史记录，先显示“今天”标记，随后交替显示来自用户和 CI 的消息，右侧带有滚动条" width="810" height="526">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，可以将其放在窗口树中任何接受该类型的位置。

```go
func messageScrollerExample() fluidui.Element {
	return fluidui.NewMessageScroller(fluidui.MessageScrollerOptions{
		Padding: fluidui.AllEdges(12),
		Flex:    &fluidui.FlexStyle{Height: fluidui.Px(340)},
		Messages: []fluidui.Element{
			fluidui.NewMarker("Today", fluidui.MarkerProps{}),
			fluidui.NewMessage("Did the build finish?", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
			fluidui.NewMessage("Yes, all 214 tests passed.", fluidui.MessageProps{Author: "CI", Initials: "CI"}),
			fluidui.NewMessage("Great, can you tag a release?", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
			fluidui.NewMessage("Tagged v2.4.0 and started the publish job.", fluidui.MessageProps{Author: "CI", Initials: "CI"}),
			fluidui.NewMessage("Thank you!", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
		},
	})
}
```

## API

### NewMessageScroller

```go
func NewMessageScroller(options MessageScrollerOptions) Element
```

NewMessageScroller 是一个会在消息到达时保持读者阅读位置的对话视图。Options.ID 会替换为 id。使用 Into 可访问其\*MessageScroller。

### MessageScrollerOptions

```go
type MessageScrollerOptions struct {
	ID, Parent    string
	Bounds        Rect
	Flex          *FlexStyle
	Gap           float64
	Padding       Edges
	Follow        bool
	TailThreshold float64
	// MaxWidth caps the message column, centred in the scroller, so lines stay
	// readable in a wide window. Padding is inside it; the scroll area and its
	// scroll bar still span the full width. Zero means no cap.
	MaxWidth float64
	Messages []Element
	OnChange func(MessageScrollerState)
}
```

MessageScrollerOptions 用于配置由保留的 Element 组成的垂直历史记录。默认从顶部开始。Follow 会从最新消息开始，并持续跟随传入的内容，直到读者主动滚离；滚动至末尾后会恢复跟随。Gap 默认为12逻辑像素，TailThreshold 默认为2。

### UI.AddMessageScroller

```go
func (ui *UI) AddMessageScroller(options MessageScrollerOptions) (*MessageScroller, error)
```

### MessageScroller

```go
type MessageScroller struct {
	// contains filtered or unexported fields
}
```

MessageScroller 会以第一条可见消息为基准进行重排。因此，前置添加历史记录和调整大小时会保持读者的位置，而不会在每次重排时都以底部为基准。更改内容后，请调用 UI.Layout。

#### 方法

```go
func (s *MessageScroller) Append(messages ...Element) error
```

```go
func (s *MessageScroller) JumpToLatest()
```

```go
func (s *MessageScroller) Prepend(messages ...Element) error
```

```go
func (s *MessageScroller) Root() *Widget
```

```go
func (s *MessageScroller) ScrollToMessage(id string) error
```

在可行的情况下，ScrollToMessage 会将消息顶部与视口顶部对齐。在追加或前置添加内容后，即使接下来还会进行一次布局，此请求也仍然有效。

```go
func (s *MessageScroller) SetFollow(enabled bool)
```

SetFollow 用于启用或禁用跟随。显式启用时会移至最新消息；禁用时则保持当前阅读位置不变。

```go
func (s *MessageScroller) State() MessageScrollerState
```


要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessageScroller`，并指定上面的任意名称。
