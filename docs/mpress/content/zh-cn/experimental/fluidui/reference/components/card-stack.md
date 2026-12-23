---
title: "卡片堆叠"
description: "卡片堆叠会将一张卡片显示在最前面，并让后续卡片从其后方露出一部分；用户可通过按钮、键盘或滑动在卡片间切换。它适合较短的序列，例如设置流程中的各个步骤。"
slug: "experimental/fluidui/reference/components/card-stack"
sourcePath: "experimental/fluidui/reference/components/card-stack.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/card-stack-dark.webp?theme=dark" alt="一张标题为“创建账户”的卡片，显示“第 1 步，共 3 步”，其后方露出另外两张卡片的边缘，右下角有带上一项和下一项箭头的 1 / 3 计数器" width="833" height="345">
<img src="/assets/fluidui/reference/card-stack-light.webp?theme=light" alt="一张标题为“创建账户”的卡片，显示“第 1 步，共 3 步”，其后方露出另外两张卡片的边缘，右下角有带上一项和下一项箭头的 1 / 3 计数器" width="833" height="345">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

```go
func cardStackExample() fluidui.Element {
	return fluidui.NewCardStack(fluidui.CardStackProps{Label: "Setup steps", Height: 200},
		fluidui.CardStackCard{Title: "Create an account", Description: "Step 1 of 3",
			Content: []fluidui.Element{fluidui.NewText("Choose a name and a password.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Verify your email", Description: "Step 2 of 3",
			Content: []fluidui.Element{fluidui.NewText("Follow the link we sent you.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Invite your team", Description: "Step 3 of 3",
			Content: []fluidui.Element{fluidui.NewText("Add colleagues by email address.", fluidui.TextProps{})}})
}
```

## API

### NewCardStack

```go
func NewCardStack(props CardStackProps, cards ...CardStackCard) Element
```

NewCardStack 将保留式弹性布局卡片组合到一个可获得焦点的堆叠根节点中。该根节点以组的形式公开当前活动位置和标签。每张可见卡片都是一个带标签的组；其标题和描述文本不会出现在无障碍树中，以免重复标签。

键盘：按 Left/Up 和 Right/Down 在卡片间移动，按 Home/End 跳到一端。指针：水平拖动当前活动卡片可切换卡片，按下活动卡片后方的卡片可将其移到前面。生成的上一项和下一项控件支持常规按钮激活方式，包括无障碍操作。生成的 ID 分别为“\<id>::card:\<index>”、“\<id>::previous”、“\<id>::next”、“\<id>::position”、“\<id>::controls”和“\<id>::focus-ring”。使用 Into 获取其\*CardStack。

### CardStackProps

```go
type CardStackProps struct {
	Label         string
	Active        int
	Depth         int
	Height        float64
	Loop          bool
	HideControls  bool
	ReducedMotion bool
	Motion        *Transition
	OnChange      func(CardStackState)
}
```

CardStackProps 用于配置一组有序卡片。只有当前活动卡片可以交互；其相邻卡片仍显示在后方，以提供上下文。

Depth 是当前活动卡片后方可见的卡片数量。零值使用默认值3；负值仅显示当前活动卡片。卡片数量会限制在可用数量以内。Height 默认为240逻辑像素。

启用 Loop 后，导航会在首尾之间循环。未启用时，Next 和 Previous 会在两端停止。动画默认为时长220ms、采用缓出的变换；启用 ReducedMotion 时则会立即切换。可以隐藏控件，同时仍保留键盘和滑动导航。

### CardStackCard

```go
type CardStackCard struct {
	ID, Title, Description string
	Content                []Element
}
```

CardStackCard 表示一张保留式卡片。ID 可选；空 ID 会变为“\<stack-id>::card:\<index>”。Title 和 Description 绘制在 Content 上方，同时构成卡片的无障碍标签和描述。

### CardStackState

```go
type CardStackState struct {
	Index, Count         int
	ActiveID, Title      string
	CanPrevious, CanNext bool
}
```

CardStackState 描述当前活动位置以及导航是否可用。

### CardStack

```go
type CardStack struct {
	// contains filtered or unexported fields
}
```

#### 方法

```go
func (s *CardStack) Active() int
```

Active 返回从零开始计数的当前活动卡片索引。

```go
func (s *CardStack) Next() bool
```

Next 选择后一张卡片，并报告位置是否发生变化。

```go
func (s *CardStack) Previous() bool
```

Previous 选择前一张卡片，并报告位置是否发生变化。

```go
func (s *CardStack) SetActive(index int) bool
```

SetActive 选择一张卡片，并报告当前活动位置是否发生变化。未启用 Loop 时，索引会限制在可用范围内。

```go
func (s *CardStack) State() CardStackState
```

State 返回当前位置以及导航是否可用。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCardStack`，并使用上面的任意名称。
