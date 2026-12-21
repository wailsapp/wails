---
title: "抽屉"
description: "抽屉是从底部边缘升起并可吸附到不同尺寸的面板。用户可以拖动其手柄，或在手柄上使用方向键，使其变高或变矮。"
slug: "experimental/fluidui/reference/components/drawer"
sourcePath: "experimental/fluidui/reference/components/drawer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/drawer-dark.webp?theme=dark" alt="窗口底部打开的抽屉，带有拖动手柄、标题“每日活动目标”、一段说明、一个滑块和一个“完成”按钮；窗口其余区域已变暗，手柄上方显示一个小工具提示" width="840" height="380">
<img src="/assets/fluidui/reference/drawer-light.webp?theme=light" alt="窗口底部打开的抽屉，带有拖动手柄、标题“每日活动目标”、一段说明、一个滑块和一个“完成”按钮；窗口其余区域已变暗，手柄上方显示一个小工具提示" width="840" height="380">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型的位置。

```go
func drawerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Set daily goal", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "goal"}).ID("open"),
		// A drawer rises from the bottom and snaps to the sizes in SnapPoints; drag its handle or use the arrow keys.
		fluidui.NewDrawer(fluidui.DrawerOptions{
			Title:       "Daily move goal",
			Description: "Set how many calories you want to burn each day.",
			SnapPoints:  []float64{.6, .9},
			Content: []fluidui.Element{
				fluidui.NewSlider(fluidui.SliderProps{Value: 350, Min: 100, Max: 800}),
			},
			Footer: []fluidui.Element{fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "goal"})},
		}).ID("goal"))
}
```

## API

### NewDrawer

```go
func NewDrawer(options DrawerOptions) Element
```

NewDrawer 是一个可吸附到不同尺寸并可通过握柄拖动的面板。Options.ID 会被 id 替换。使用 Into 可访问其\*Drawer。

### DrawerOptions

```go
type DrawerOptions struct {
	ID, Parent, Title, Description string
	Side                           SheetSide
	SnapPoints                     []float64
	InitialSnap                    int
	Open                           bool
	Content, Footer                []Element
	AnimationDuration              time.Duration
	OnEvent                        func(Event)
	OnOpenChange                   func(bool)
	OnSnapChange                   func(DrawerSnap)
}
```

DrawerOptions 由一个模态 Sheet、可通过键盘操作的拖动手柄、可独立滚动的 Content 和固定的 Footer 组成。Side 默认为底部。SnapPoints 是视口相关轴在 (0,1] 范围内按升序排列的比例值；省略时，吸附点默认为50% 和85%。InitialSnap 是从零开始的索引。AnimationDuration 可选；它使用 UI.Update 的时钟在吸附点之间应用缓动动画，设为零则立即应用更改。打开和关闭操作使用现有的模态生命周期。

### Drawer

```go
type Drawer struct {
	HandleID, ContentID, BodyID, FooterID string
	// contains filtered or unexported fields
}
```

Drawer 是一个保留状态的 Sheet 控制器。Root 可以作为普通按钮的 Trigger 或 CloseTarget。拖动仅限于 HandleID，因此滚动和编辑内容绝不会触发抽屉手势。

### UI.AddDrawer

```go
func (ui *UI) AddDrawer(options DrawerOptions) (*Drawer, error)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay 会显示对话框或弹出框、发出 OpenChange，并将焦点移到其第一个已启用的子项。关闭后会恢复先前的焦点。对话框会将键盘焦点限制在其内部。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDrawer`，并使用上面的任意名称。
