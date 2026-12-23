---
title: "卡片"
description: "卡片是一种带边框的面板，用于组织相关内容。设置标题、描述或操作后，卡片会在细分隔线上方显示页眉，其余所有内容均位于下方。"
slug: "experimental/fluidui/reference/components/card"
sourcePath: "experimental/fluidui/reference/components/card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/card-dark.webp?theme=dark" alt="一张标题为“团队方案”的卡片，标题右侧有“热门”徽章，并包含描述、价格、席位说明和“选择方案”按钮" width="588" height="324">
<img src="/assets/fluidui/reference/card-light.webp?theme=light" alt="一张标题为“团队方案”的卡片，标题右侧有“热门”徽章，并包含描述、价格、席位说明和“选择方案”按钮" width="588" height="324">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型的位置。

```go
func cardExample() fluidui.Element {
	return fluidui.NewCard(fluidui.CardProps{
		Title: "Team plan", Description: "Everything your team needs to ship.",
		Actions: []fluidui.Element{fluidui.NewBadge("Popular", fluidui.Secondary)}},
		fluidui.NewText("$24 per seat each month", fluidui.TextProps{Weight: 600}),
		fluidui.NewText("Up to 20 seats, 100 GB of shared storage.", fluidui.TextProps{}),
		fluidui.NewButton("Choose plan", fluidui.ButtonProps{})).ID("plan").
		WithWidth(fluidui.Px(380))
}
```

## API

### NewCard

```go
func NewCard(props CardProps, children ...Element) Element
```

NewCard 是一个容器：其子元素参与布局和交互。

### CardProps

```go
type CardProps struct {
	Title, Description string
	Actions            []Element
	Layout             *FlexStyle
}
```

CardProps 控制卡片的页眉和内容布局。

设置 Title、Description 或 Actions 后，卡片会显示页眉：标题位于顶部，描述以弱化文本显示在标题下方，操作位于页眉末端，整个页眉位于细分隔线上方。此时若 Layout 为 nil，内容将按列布局，内边距为16px，间距为8px；若没有页眉，内容同样按列布局，但内边距为24px，间距为16px。若提供了布局，则会原样使用。

若要在终端中查看此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCard`，并使用上方任意名称。
