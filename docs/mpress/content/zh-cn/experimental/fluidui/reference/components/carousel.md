---
title: "轮播组件"
description: "轮播组件是一排可通过拖动、方向键或其按钮横向滚动的幻灯片。它可以循环播放、纵向运行，也可以一次显示多张幻灯片。"
slug: "experimental/fluidui/reference/components/carousel"
sourcePath: "experimental/fluidui/reference/components/carousel.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/carousel-dark.webp?theme=dark" alt="轮播图中的一张标题为“山脉”的卡片，显示第 1 张照片，共 4 张，其两侧分别有一个圆形的上一张箭头按钮和下一张箭头按钮" width="830" height="280">
<img src="/assets/fluidui/reference/carousel-light.webp?theme=light" alt="轮播中有一张标题为“山脉”的卡片，显示第 1 张照片（共 4 张），卡片两侧分别有一个圆形的上一张箭头按钮和下一张箭头按钮" width="830" height="280">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可以放在窗口树中任何接受该类型的位置。

```go
func carouselExample() fluidui.Element {
	var slides []fluidui.Element
	for i, title := range []string{"Mountains", "Lakes", "Forests", "Deserts"} {
		slides = append(slides, fluidui.NewCard(fluidui.CardProps{Title: title, Description: fmt.Sprintf("Photo %d of 4", i+1)},
			fluidui.NewText("Drag, use the arrow keys or press a button.", fluidui.TextProps{}).ID(fmt.Sprintf("caption-%d", i))).ID(fmt.Sprintf("slide-%d", i)))
	}
	// The buttons sit 16px outside the slides, so leave room for them.
	return fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.Edges{Left: 48, Right: 48}},
		fluidui.NewCarousel(fluidui.CarouselProps{Options: fluidui.CarouselOptions{Loop: true}}, slides...).
			WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(160)}))
}
```

## API

### NewCarousel

```go
func NewCarousel(props CarouselProps, slides ...Element) Element
```

### CarouselProps

```go
type CarouselProps struct {
	Options  CarouselOptions
	OnChange func(CarouselState)
}
```

### CarouselOptions

```go
type CarouselOptions struct {
	Vertical, Loop, HideControls bool
	ReducedMotion                bool
	Gap                          float64
	Index                        int
	Align                        CarouselAlign
}
```

CarouselOptions 将轮播组件的直接子项配置为保留状态的幻灯片。Bounds 描述裁剪后的幻灯片视口。标准的32px 导航按钮位于其外侧16px 处；请在周围布局的两侧各预留48px。Gap 默认为16个逻辑像素。幻灯片的 FlexStyle.Basis 控制其槽位大小（包括间隙）；auto 会填满视口。Percent(50) 可容纳两张幻灯片。Index 是从零开始的吸附位置；在受约束的两端，一个吸附位置可能包含多张幻灯片。导航或调整大小使幻灯片移动时，其控件状态会保留。鼠标拖动使用弹簧效果，并根据速度确定最终停靠位置。除非在本地或 UI 上设置了 ReducedMotion，否则导航按钮、按键和 ScrollCarouselTo 都会使用动画。启用减少动态效果后，轮播组件会跟随指针移动并立即停靠。不提供自动播放功能。

### CarouselState

```go
type CarouselState struct {
	Index, Count         int
	CanPrevious, CanNext bool
}
```

CarouselState 描述当前吸附索引、吸附位置数量以及导航是否可用。当一次可容纳多张幻灯片时，Count 可能小于幻灯片数量。所选幻灯片发生变化后，轮播组件的 Change 事件会携带此值。

### CarouselAlign

```go
type CarouselAlign uint8
```

CarouselAlign 控制幻灯片在其吸附点的位置。对于非循环轮播组件，在任一端都会约束内容，以免末端出现空白边距。

```go
const (
	CarouselCenter CarouselAlign = iota
	CarouselStart
	CarouselEnd
)
```

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCarousel`，并使用上面的任意名称。
