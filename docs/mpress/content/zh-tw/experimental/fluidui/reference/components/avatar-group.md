---
title: "头像组"
description: "頭像群組可同時顯示多位使用者，並以重疊堆疊或並排方式呈現。當成員數量超過 Max 時，會顯示 Max 個圓形，其中最後一個以 +N 表示其餘成員。"
slug: "experimental/fluidui/reference/components/avatar-group"
sourcePath: "experimental/fluidui/reference/components/avatar-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/avatar-group-dark.webp?theme=dark" alt="四个相互重叠的圆圈，其中三个显示姓名首字母，第四个显示 +3；下方是一排三个彼此分开的较大头像" width="237" height="190">
<img src="/assets/fluidui/reference/avatar-group-light.webp?theme=light" alt="四个相互重叠的圆圈，其中三个显示姓名首字母，第四个显示 +3；下方是一排三个彼此分开的较大头像" width="237" height="190">
</figure>

## 示例

以下代码绘制了上图。它会返回一个`Element`，可放在窗口树中任何接受该类型的位置。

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

NewAvatarGroup 将保留的 NewAvatar 小组件组合在一个弹性布局行中，并在成员数超过 Max 时添加可聚焦的溢出按钮。该组会公开一个带标签的组节点；每个渲染的头像会公开其成员姓名；溢出按钮可使用键盘操作，其无障碍标签和工具提示会列出隐藏的成员及其人数。

生成的子项 ID 为「\<id>::avatar:\<index>」和「\<id>::overflow」。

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

AvatarGroupProps 用于配置水平头像组。Size 默认为32逻辑像素，并限制在\[16, 96]范围内。Align 默认为 AlignCenter。

在 AvatarGroupStack 模式中，Overlap 表示一个成员的直径被下一个成员遮住的比例；设为零时使用0.25（在默认尺寸下为八个像素），结果会限制在\[0, 0.9]范围内。AvatarGroupRow 则改用 Gap，其默认值为四个像素。

Max 是渲染的最大圆圈数，其中包括溢出指示器。设为零时会渲染所有成员。例如，八个成员且 Max 为4时，会渲染三个头像和一个「+5」指示器。

Label 会作为组的无障碍名称前缀；成员人数会自动附加。Ring 用于指定重叠成员后方的分隔色；设为 nil 时会沿用当前主题的背景色。

### AvatarMember

```go
type AvatarMember struct {
	Name     string
	Fallback string
	Image    *Bitmap
	Fit      ImageFit
}
```

AvatarMember 表示 AvatarGroup 中的一个人。Name 用于无障碍语义和溢出指示器的工具提示；若为空，则使用 Fallback。Image 和 Fit 会转交给 NewAvatar。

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

若要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAvatarGroup`，并使用上方任一名称。
