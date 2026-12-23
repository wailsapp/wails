---
title: "布局"
description: "排列 FluidUI 窗口：行与列、间距、尺寸、换行、网格、滚动和窄屏幕。"
slug: "experimental/fluidui/layout"
sourcePath: "experimental/fluidui/layout.md"
---

FluidUI 使用与 CSS 类似的 Flexbox 布局，但没有样式表。将元素放入行和列中，再调用其方法来设置间距和尺寸。如果尚未构建窗口，请从[快速入门](/experimental/fluidui/first-app/)开始。

## 行与列

`fluidui.FlexRow`从左到右排列其子元素，`fluidui.FlexColumn`则从上到下排列。两者都可以接受任意数量的元素，包括其他行和列：

```go
fluidui.FlexColumn(
	fluidui.Text("Delete this file?"),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Delete").Variant(fluidui.Destructive),
	).Gap(8),
).Gap(12).Padding(24)
```

除非为最外层元素设置了自身的宽度或高度，否则它会填满窗口。

@image{light="/assets/fluidui/guides/layout-rows-columns-light.webp" dark="/assets/fluidui/guides/layout-rows-columns-dark.webp" alt="左侧是一个 FlexRow，方框 1、2 和 3 横向并排；右侧是一个 FlexColumn，相同的方框纵向依次排列"}

## 间隙与内边距

`Gap`是子元素之间的间隙。`Padding`是元素边缘内侧的空间，`Margin`是边缘外侧的空间。尺寸以逻辑像素为单位，因此在高密度屏幕上看起来相同。

`Padding`和`Margin`可以接受一个值，用于所有边；两个值，依次用于上下和左右；或四个值，依次用于上、右、下、左。其他数量的值都会被忽略。`GapXY(row, column)`可分别为行和列设置不同的间隙。

@image{light="/assets/fluidui/guides/layout-gap-padding-light.webp" dark="/assets/fluidui/guides/layout-gap-padding-dark.webp" alt="三个方框在带底色的容器内排列成一行：四周 24 像素宽的区域标记为 Padding(24)，方框之间 12 像素宽的间距标记为 Gap(12)"}

## 链式方法与 FlexStyle

指南中使用链式方法。[组件页面](/experimental/fluidui/reference/components/)通常改用带有`fluidui.FlexStyle`的`fluidui.NewFlex`。两种方式产生相同的结果：

```go
fluidui.FlexColumn(title).Gap(12).Padding(24).Align(fluidui.AlignCenter)

fluidui.NewFlex(fluidui.FlexStyle{
	Direction:  fluidui.Column,
	Gap:        12,
	Padding:    fluidui.AllEdges(24),
	AlignItems: fluidui.AlignCenter,
}, title)
```

| 方法 | `FlexStyle`字段 |
| --- | --- |
| `FlexRow`, `FlexColumn` | `Direction: fluidui.Row`或`fluidui.Column` |
| `Gap(12)` | `Gap: 12` |
| `Padding(24)` | `Padding: fluidui.AllEdges(24)` |
| `Align(a)` | `AlignItems: a` |
| `AlignSelf(a)` | `AlignSelf: a` |
| `Justify(j)` | `Justify: j` |
| `Wrap()` | `Wrap: fluidui.Wrap` |
| `Grow(1)` | `Grow: 1` |
| `NoShrink()` | `NoShrink: true` |
| `Basis(l)`, `Width(l)`, `Height(l)` | `Basis: l`, `Width: l`, `Height: l` |

留空的`FlexStyle`表示行。`WithFlex(style)`会替换元素的整个布局样式，因此未指定的字段会被重置。若只需更改一项，请改用对应的方法。

## 尺寸

除非另有指定，否则元素的大小取决于其内容所需的空间。尺寸是一个`fluidui.Length`：

- `fluidui.Px(280)`是固定数量的逻辑像素。
- `fluidui.Percent(50)`是父元素的一半。请写`50`，不要写`0.5`。
- `fluidui.TextPx(32)`类似于`Px`，但会随系统文本大小一起增大。请将它用于容纳文本的控件高度。

将其传给`Width`、`Height`、`MinWidth`、`MaxWidth`、`MinHeight`或`MaxHeight`。此外还有一些快捷方法：

| 方法 | 作用 |
| --- | --- |
| `Size(48, 48)` | 以像素为单位设置宽度和高度 |
| `Fluid()` | 宽度为100% |
| `Fill()` | 宽度和高度均为100% |

@image{light="/assets/fluidui/guides/layout-sizing-light.webp" dark="/assets/fluidui/guides/layout-sizing-dark.webp" alt="同一容器中有四个条块：一个宽度仅够容纳其标签，一个宽 280 像素，一个宽度为容器的一半，另一个通过 Fluid() 填满容器"}

## 伸展与收缩

在行或列中，`Grow`用于分配剩余空间。设置了`Grow(2)`的元素获得的剩余空间是设置了`Grow(1)`的元素的两倍。`Basis`是在分配空间之前，元素沿行或列方向的初始尺寸。

要使各列等宽而不受其内容影响，请让每列都从零开始：

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("One")).Grow(1).Basis(fluidui.Px(0)),
	fluidui.Card(fluidui.Text("A much longer second card")).Grow(1).Basis(fluidui.Px(0)),
).Gap(12)
```

空间不足时，元素会收缩。它们可能收缩至零，因此在这会造成问题的地方设置`MinWidth`或`MinHeight`，或者调用`NoShrink`来保持元素的尺寸：

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("Fixed")).Width(fluidui.Px(120)).NoShrink(),
	fluidui.Card(fluidui.Text("The rest")).Grow(1),
).Gap(12)
```

@image{light="/assets/fluidui/guides/layout-grow-light.webp" dark="/assets/fluidui/guides/layout-grow-dark.webp" alt="三行：两个从零基准开始等比例增长的框；一个框与另一个增长速度为其两倍、最终更宽的框并排；以及一个固定为 120 像素且不会收缩的框，与另一个增长并占据剩余空间的框并排"}

## 对齐

`Justify`沿行或列方向放置子元素。`Align`则沿其交叉方向放置子元素。两者都在父元素上设置。

- `Justify`：`JustifyStart`、`JustifyCenter`、`JustifyEnd`、`SpaceBetween`、`SpaceAround`和`SpaceEvenly`。
- `Align`：`AlignStretch`、`AlignStart`、`AlignCenter`、`AlignEnd`和`AlignBaseline`。如果均未设置，子元素会沿交叉方向伸展。

每个名称都位于`fluidui`包中，例如`fluidui.SpaceBetween`。`AlignSelf`可让某个子元素采用不同于其他子元素的设置，`Center()`则让子元素在两个方向上都居中。

@image{light="/assets/fluidui/guides/layout-justify-light.webp" dark="/assets/fluidui/guides/layout-justify-dark.webp" alt="六行布局，每行三个方框，分别通过 JustifyStart、JustifyCenter、JustifyEnd、SpaceBetween、SpaceAround 和 SpaceEvenly 沿行方向排列"}

@image{light="/assets/fluidui/guides/layout-align-light.webp" dark="/assets/fluidui/guides/layout-align-dark.webp" alt="四行布局，每行三个高度不同的方框，分别通过 AlignStretch、AlignStart、AlignCenter 和 AlignEnd 沿行的交叉方向排列；使用 AlignStretch 时，方框会填满行高"}

## 换行

当子元素无法容纳在一行中时，`Wrap()`允许该行继续排到新的一行。为每个子元素设置`Basis`作为其期望宽度，并设置`Grow(1)`以填满所在行。

@image{light="/assets/fluidui/guides/layout-wrap-light.webp" dark="/assets/fluidui/guides/layout-wrap-dark.webp" alt="一行中有七个使用 Wrap() 的方框：第一行容纳四个，其余三个换到第二行，每一行中的方框都会增长以填满该行"}

## 网格

若要让各行和各列彼此对齐，请使用`fluidui.NewGrid`。指定每列的宽度后，子元素会依次填充单元格：

```go
fluidui.NewGrid(fluidui.GridStyle{
	Columns: []fluidui.GridTrack{fluidui.FixedTrack(120), fluidui.FractionTrack(1)},
},
	fluidui.Text("Name"),
	fluidui.Input().Fluid(),
	fluidui.Text("Email"),
	fluidui.Input().Fluid(),
	fluidui.Button("Save").InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1}),
).Gap(12)
```

@image{light="/assets/fluidui/guides/layout-grid-light.webp" dark="/assets/fluidui/guides/layout-grid-dark.webp" alt="网格示例绘制的表单：Name 和 Email 标签位于宽 120 像素的列中，旁边的输入框填满剩余空间，下方的 Save 按钮横跨两列"}

`FixedTrack` 表示以像素为单位的宽度，`FractionTrack` 表示剩余空间的一个份额，`ContentTrack` 表示与其内容等宽。`InGrid` 用于放置一个子项。列从 1 开始计数，`ColumnSpan` 为 `-1` 时会延伸至最后一列。

## 滚动

窗口不会自行滚动。请将可能无法完全容纳的内容放入`fluidui.ScrollArea`：

```go
fluidui.ScrollArea(
	fluidui.FlexColumn(rows...).Gap(8).Fluid(),
).Fill()
```

- 滚动区域的初始尺寸是300乘200。使用`Fill`、`Size`或`Height`为其设置尺寸。
- 在其中放置一个行或列，再将其他所有内容放到该行或列中。
- 内容的宽度仅为其请求的宽度，因此请添加`Fluid()`以填满该区域。

对于很长的记录列表，请使用`fluidui.List`。它会自行滚动，并且只构建视野内的行：请参阅[笔记应用](/experimental/fluidui/notes-app/)。

## 窄窗口与手机

同一套布局可在桌面设备和手机上运行，因此应允许其换行。此程序由侧边栏和旁边的一些卡片组成。在宽窗口中，两者并排显示。当空间不足以同时容纳两者时，内容会移到侧边栏下方：

<!-- compile: layout -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// bookCard is one book in the list.
func bookCard(title, author string) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(title).Weight(600),
		fluidui.Text(author).FontSize(12).Muted(),
	).Gap(4).Padding(16).Basis(fluidui.Px(180)).Grow(1)
}

func library() fluidui.Element {
	sidebar := fluidui.FlexColumn(
		fluidui.Text("Library").FontSize(20).Weight(700),
		fluidui.Button("All books").Variant(fluidui.Secondary),
		fluidui.Button("Reading now").Variant(fluidui.Ghost),
		fluidui.Button("Finished").Variant(fluidui.Ghost),
	).Gap(8).Padding(16).Basis(fluidui.Px(200)).Grow(1).
		Background(fluidui.Solid(fluidui.ColorMuted))

	content := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("All books").FontSize(24).Weight(600),
			fluidui.Button("Add book"),
		).Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(12),
		fluidui.FlexRow(
			bookCard("Middlemarch", "George Eliot"),
			bookCard("Kindred", "Octavia E. Butler"),
			bookCard("Stoner", "John Williams"),
			bookCard("Beloved", "Toni Morrison"),
			bookCard("Orlando", "Virginia Woolf"),
		).Wrap().Gap(12),
	).Gap(16).Padding(24).Basis(fluidui.Px(400)).Grow(4)

	return fluidui.ScrollArea(
		fluidui.FlexRow(sidebar, content).Wrap().Fluid().MinHeight(fluidui.Percent(100)),
	).Fill()
}

func main() {
	app := application.New(application.Options{
		Name: "Library",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Library", Width: 900, Height: 560,
		Content: window.Content(library),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- 侧边栏请求200像素，内容请求400。当窗口小于600时，`Wrap`会将它们排成两行。随后，`Grow`会让两者各自伸展至窗口宽度。
- 在宽窗口中，内容的伸展量是侧边栏的四倍。
- 卡片以同样的方式换行，每行可以显示三张、两张或一张。
- `MinHeight(fluidui.Percent(100))`使页面高度至少与窗口相同。

若想在不调整窗口大小的情况下查看窄屏布局，请为其拍摄图片：

```sh
wails3 shot --width 390 --height 800
```

[手机和平板电脑](/experimental/fluidui/mobile/)介绍了如何在设备上运行它。

下一篇：[状态与绑定](/experimental/fluidui/state/)。
