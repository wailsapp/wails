---
title: "工具提示"
description: "工具提示是一段简短的提示信息，当指针停留在控件上或控件获得键盘焦点时，会显示在控件旁边。任何元素都可以使用 WithTooltip 添加工具提示，WithTooltipOptions 则用于设置其方位、对齐方式和宽度。"
slug: "experimental/fluidui/reference/components/tooltip"
sourcePath: "experimental/fluidui/reference/components/tooltip.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tooltip-dark.webp?theme=dark" alt="一个“保存”按钮，其下方有一条左边缘对齐的小提示，内容为“保存文档 (Ctrl+S)”，旁边是一个“共享”按钮" width="313" height="151">
<img src="/assets/fluidui/reference/tooltip-light.webp?theme=light" alt="一个“保存”按钮，其下方有一条左边缘对齐的小提示，内容为“保存文档 (Ctrl+S)”，旁边是一个“共享”按钮" width="313" height="151">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可以放在窗口树中任何接受该类型的位置。

```go
func tooltipExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		// Any element can have a tooltip. It shows on hover, and at once on keyboard focus.
		fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline}).ID("save").
			WithTooltip("Save the document (Ctrl+S)").
			WithTooltipOptions(fluidui.TooltipOptions{Side: fluidui.HoverBottom, Align: fluidui.HoverStart}),
		fluidui.NewButton("Share", fluidui.ButtonProps{Variant: fluidui.Outline}).
			WithTooltip("Anyone with the link can view").
			WithTooltipOptions(fluidui.TooltipOptions{MaxWidth: 160}))
}
```

## API

### Element.WithTooltip

```go
func (e Element) WithTooltip(text string) Element
```

WithTooltip 为元素的根微件添加工具提示。

### Element.WithTooltipOptions

```go
func (e Element) WithTooltipOptions(options TooltipOptions) Element
```

WithTooltipOptions 配置 WithTooltip 的位置、延迟和悬停行为。

### TooltipOptions

```go
type TooltipOptions struct {
	Side              TooltipSide
	Align             TooltipAlign
	SideOffset        float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
	// MaxWidth limits the content's border-box width in logical pixels. Zero
	// preserves the natural width. A positive limit also fits the viewport.
	MaxWidth float64
	// OpenDelay overrides UI.TooltipTiming.OpenDelay; nil inherits it.
	OpenDelay *time.Duration
	// DisableHoverableContent closes the tooltip when the pointer leaves its trigger.
	DisableHoverableContent bool
}
```

TooltipOptions 控制已附加的工具提示。默认值与 Australis 一致：位于顶部、居中、方位偏移为零，并启用视口碰撞处理。测得的 10px 箭头尺寸会加到 SideOffset 上。起始/末端对齐遵循触发元素的文本方向。显式设置为正值的 TooltipBounds 宽度和高度会保留手动定位。

### TooltipTiming

```go
type TooltipTiming struct {
	OpenDelay time.Duration
	SkipDelay time.Duration
}
```

TooltipTiming 配置 UI 中所有已附加的工具提示。OpenDelay 默认为零（与 Australis 一致）。NewUI 使用 300ms 的 SkipDelay：一个工具提示关闭后，如果在该时间间隔内悬停到另一个触发元素上，新的工具提示会立即打开。设为零会禁用跳过延迟。通过键盘获得焦点时始终立即打开。负时长按零处理。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.WithTooltip`，并使用上面的任意名称。
