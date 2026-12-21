---
title: "抽屜"
description: "抽屜是從底部邊緣升起，並可吸附於不同尺寸的面板。使用者可拖曳其把手，或在把手上使用方向鍵，將抽屜調高或調低。"
slug: "experimental/fluidui/reference/components/drawer"
sourcePath: "experimental/fluidui/reference/components/drawer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/drawer-dark.webp?theme=dark" alt="視窗底部開啟的抽屜，帶有拖曳把手、標題「每日活動目標」、說明、滑桿及「完成」按鈕；抽屜覆蓋在變暗的視窗上，把手上方有一個小型工具提示" width="840" height="380">
<img src="/assets/fluidui/reference/drawer-light.webp?theme=light" alt="視窗底部開啟的抽屜，帶有拖曳把手、標題「每日活動目標」、說明、滑桿及「完成」按鈕；抽屜覆蓋在變暗的視窗上，把手上方有一個小型工具提示" width="840" height="380">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，你可以將其放在視窗樹中任何接受此類項目的位置。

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

NewDrawer 是可吸附於不同尺寸，並可透過握把拖曳的面板。Options.ID 會由 id 取代。使用 Into 可存取其\*Drawer。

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

DrawerOptions 組合了一個模態 Sheet，其中包含可透過鍵盤操作的拖曳把手、可獨立捲動的 Content，以及固定的 Footer。Side 預設為 bottom。SnapPoints 是檢視區相關軸在 (0,1] 範圍內依序遞增的比例；若省略，吸附點預設為50% 和85%。InitialSnap 是以零為起始值的索引。AnimationDuration 可選擇使用 UI.Update 的時鐘，在吸附點之間套用緩動動畫；設為零時會立即套用變更。開啟與關閉沿用既有的模態生命週期。

### Drawer

```go
type Drawer struct {
	HandleID, ContentID, BodyID, FooterID string
	// contains filtered or unexported fields
}
```

Drawer 是保留式 Sheet 控制器。Root 可以是一般按鈕的 Trigger 或 CloseTarget。拖曳僅限於 HandleID，因此捲動或編輯內容絕不會啟動抽屜手勢。

### UI.AddDrawer

```go
func (ui *UI) AddDrawer(options DrawerOptions) (*Drawer, error)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay 會顯示對話方塊或彈出式內容、發出 OpenChange，並將焦點移至第一個已啟用的子項目。關閉後會還原先前的焦點。對話方塊會將鍵盤焦點限制在其中。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDrawer`，並使用上方任一名稱。
