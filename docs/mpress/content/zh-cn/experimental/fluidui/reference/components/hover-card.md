---
title: "悬停卡片"
description: "当指针停留在链接或名称上时，悬停卡片会预览其指向的内容；指针移开时，卡片会关闭。它用于展示用户可以跳过的额外详细信息。"
slug: "experimental/fluidui/reference/components/hover-card"
sourcePath: "experimental/fluidui/reference/components/hover-card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hover-card-dark.webp?theme=dark" alt="一行“发布者”文本和一个 @wails 链接，链接下方打开着一张标题为“Wails 团队”并带有简短说明的卡片" width="399" height="230">
<img src="/assets/fluidui/reference/hover-card-light.webp?theme=light" alt="一行“发布者”文本和一个 @wails 链接，链接下方打开着一张标题为“Wails 团队”并带有简短说明的卡片" width="399" height="230">
</figure>

## 示例

以上图片由这段代码绘制。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型的位置。

```go
func hoverCardExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
		fluidui.NewText("Released by", fluidui.TextProps{}),
		fluidui.NewButton("@wails", fluidui.ButtonProps{Variant: fluidui.Link}).ID("author"),
		// The card opens when the pointer rests on the anchor, and closes when it leaves.
		fluidui.NewHoverCard(fluidui.HoverCardProps{
			Title:       "The Wails team",
			Description: "Build desktop apps in Go with a native look. Joined March 2019.",
			Options:     fluidui.HoverCardOptions{AnchorID: "author"},
		}).ID("author-card"))
}
```

## API

### NewHoverCard

```go
func NewHoverCard(props HoverCardProps, children ...Element) Element
```

### HoverCardProps

```go
type HoverCardProps struct {
	Title, Description string
	Options            HoverCardOptions
	OnOpenChange       func(bool)
}
```

### HoverCardOptions

```go
type HoverCardOptions struct {
	AnchorID              string
	Side                  HoverCardSide
	Align                 HoverCardAlign
	SideOffset            *float64
	AlignOffset           float64
	OpenDelay, CloseDelay *time.Duration
	CollisionPadding      float64
	Manual                bool
	// contains filtered or unexported fields
}
```

HoverCardOptions 将非模态预览附加到现有部件。延迟为 nil 时，使用 Radix 的默认值：打开延迟700毫秒，关闭延迟300毫秒；指向零值的指针表示立即执行。SideOffset 为 nil 时取4像素。Side 和 Align 分别默认为 bottom 和 center。Bounds.W 默认为256像素，Bounds.H 则根据内容确定。Parent 默认为锚点的父级，从而保留模态所有权，同时让卡片本身不受祖先元素裁剪。Text/Content 构成可选择的标题和正文。支持任意子部件，但与 Radix HoverCard 一样，它们不参与按 Tab 键进行的顺序导航。

Manual 用于按用户请求显示的卡片：锚点上的指针和焦点不会产生任何效果，卡片通过 OpenHoverCard 和 CloseHoverCard 打开和关闭。卡片仍为非模态，因此在卡片外按下或按 Escape 键仍会将其关闭，而且按下操作会继续传递到实际落点。AlignOffset 沿锚点边缘移动卡片。

### UI.OpenHoverCard

```go
func (ui *UI) OpenHoverCard(id string) error
```

OpenHoverCard 会立即打开卡片，既不移动焦点，也不中断指针手势。要使用配置的延迟，请结合指针/焦点事件与 StepHoverCards。

### UI.CloseHoverCard

```go
func (ui *UI) CloseHoverCard(id string) error
```

CloseHoverCard 会立即关闭卡片。保持不动的指针或焦点不会重新打开已关闭的预览；离开并重新进入锚点后，会启动新的延迟。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoverCard`，并使用上面的任意名称。
