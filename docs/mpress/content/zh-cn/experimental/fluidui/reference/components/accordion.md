---
title: "手风琴"
description: "手风琴是一组堆叠排列的标题，每个标题都可展开以显示其内容。可以一次只打开一个分区，也可以同时打开多个分区；已打开的分区还可以再次关闭。"
slug: "experimental/fluidui/reference/components/accordion"
sourcePath: "experimental/fluidui/reference/components/accordion.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/accordion-dark.webp?theme=dark" alt="包含三个问题的列表，每个问题都带有展开箭头；第一个关于配送的问题已打开并显示答案，另外两个则处于关闭状态" width="828" height="298">
<img src="/assets/fluidui/reference/accordion-light.webp?theme=light" alt="包含三个问题的列表，每个问题都带有展开箭头；第一个关于配送的问题已打开并显示答案，另外两个则处于关闭状态" width="828" height="298">
</figure>

## 示例

以上图片由这段代码绘制。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

```go
func accordionExample() fluidui.Element {
	return fluidui.NewAccordion(fluidui.AccordionProps{
		Collapsible: true,
		Values:      []string{"shipping"},
		Items: []fluidui.AccordionItem{
			{Value: "shipping", Title: "How long does shipping take?", Children: []fluidui.Element{
				fluidui.NewText("Orders leave the warehouse within two working days and arrive in three to five.", fluidui.TextProps{})}},
			{Value: "returns", Title: "Can I return an order?", Children: []fluidui.Element{
				fluidui.NewText("Yes, within 30 days, as long as it is unused.", fluidui.TextProps{})}},
			{Value: "gift", Title: "Do you wrap gifts?", Children: []fluidui.Element{
				fluidui.NewText("We do, for a small fee at checkout.", fluidui.TextProps{})}},
		},
	})
}
```

## API

### NewAccordion

```go
func NewAccordion(props AccordionProps) Element
```

NewAccordion 会将实际内容子项组合到每个触发器下方。关闭的内容仍会保留，但不占用布局空间。

### AccordionProps

```go
type AccordionProps struct {
	Items                 []AccordionItem
	Values                []string
	Multiple, Collapsible bool
	OnChange              func([]string)
}
```

### AccordionItem

```go
type AccordionItem struct {
	Value, Title, Description string
	Disabled                  bool
	// Icons place Lucide icons beside the title; the disclosure chevron keeps its own slot.
	Icons    IconSlots
	Children []Element
}
```

要在终端中查看此 API，请使用上述任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAccordion`。
