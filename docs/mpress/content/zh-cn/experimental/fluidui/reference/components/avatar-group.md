---
title: "头像组"
description: "头像组可同时显示多个人，可采用重叠堆叠或并排布局。当成员数超过 Max 时，它会显示 Max 个圆形头像，其中最后一个以 +N 表示其余成员。"
slug: "experimental/fluidui/reference/components/avatar-group"
sourcePath: "experimental/fluidui/reference/components/avatar-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/avatar-group-dark.webp?theme=dark" alt="四个相互重叠的圆形，其中三个显示姓名首字母，第四个显示 +3；下方是一排三个彼此分离的较大头像" width="237" height="190">
<img src="/assets/fluidui/reference/avatar-group-light.webp?theme=light" alt="四个相互重叠的圆形，其中三个显示姓名首字母，第四个显示 +3；下方是一排三个彼此分离的较大头像" width="237" height="190">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可放在窗口树中任何接受该类型的位置。

```go
func avatarGroupExample() fluidui.Element {
	people := []fluidui.AvatarMember{
		{Name: "Maya Kim", Fallback: "MK"}, {Name: "Alex Lee", Fallback: "AL"},
		{Name: "Jon Reyes", Fallback: "JR"}, {Name: "Sam Ortiz", Fallback: "SO"},
		{Name: "Priya Nair", Fallback: "PN"}, {Name: "Tom Berg", Fallback: "TB"},
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		// Max counts the overflow circle, so six people with Max 4 show three and "+3".
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Label: "Design team", Max: 4, Size: 40}, people...),
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Label: "Reviewers", Layout: fluidui.AvatarGroupRow, Size: 40}, people[:3]...))
}
```

## API

### NewAvatarGroup

```go
func NewAvatarGroup(props AvatarGroupProps, members ...AvatarMember) Element
```

NewAvatarGroup 将保留的 NewAvatar 小部件组合到一个弹性布局行中，并在成员数超过 Max 时添加一个可聚焦的溢出按钮。该组会公开一个带标签的组节点；每个渲染出的头像会公开其成员姓名；溢出按钮可通过键盘操作，其无障碍标签和工具提示会列出隐藏成员及其数量。

生成的子项 ID 为“\<id>::avatar:\<index>”和“\<id>::overflow”。

### AvatarGroupProps

```go
type AvatarGroupProps struct {
	Label      string
	Size       float64
	Max        int
	Layout     AvatarGroupLayout
	Overlap    float64
	Gap        float64
	Align      FlexAlign
	Ring       *color.NRGBA
	OnOverflow func()
}
```

AvatarGroupProps 用于配置水平排列的头像组。Size 默认为32逻辑像素，并限制在\[16, 96]范围内。Align 默认为 AlignCenter。

在 AvatarGroupStack 模式下，Overlap 表示一个成员的直径中被下一个成员遮挡的比例；值为零时使用0.25（默认尺寸下为八像素），结果会限制在\[0, 0.9]范围内。AvatarGroupRow 则改用 Gap，默认值为四像素。

Max 是渲染的最大圆形数量，其中包括溢出指示项。值为零时会渲染所有成员。例如，当有八个成员且 Max 为4时，会渲染三个头像和一个“+5”指示项。

Label 用作该组无障碍名称的前缀；成员数量会自动追加。Ring 用于指定重叠成员后方的分隔色；值为 nil 时沿用当前主题的背景色。

### AvatarMember

```go
type AvatarMember struct {
	Name     string
	Fallback string
	Image    *Bitmap
	Fit      ImageFit
}
```

AvatarMember 表示 AvatarGroup 中的一个人。Name 用于无障碍语义和溢出指示项的工具提示；为空时使用 Fallback。Image 和 Fit 会转发给 NewAvatar。

### AvatarGroupLayout

```go
type AvatarGroupLayout uint8
```

AvatarGroupLayout 用于选择成员的排列方式。

```go
const (
	// AvatarGroupStack overlaps members from left to right. This is the default.
	AvatarGroupStack AvatarGroupLayout = iota
	// AvatarGroupRow places members side by side with AvatarGroupProps.Gap.
	AvatarGroupRow
)
```

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAvatarGroup`，并使用上面的任意名称。
