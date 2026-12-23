---
title: "彈出面板"
description: "彈出面板是在按鈕旁開啟的小型面板，可容納少量互動內容，例如簡短的表單。它不是模態面板：按一下其他位置或按 Escape 鍵即可關閉。"
slug: "experimental/fluidui/reference/components/popover"
sourcePath: "experimental/fluidui/reference/components/popover.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/popover-dark.webp?theme=dark" alt="Dimensions 按鈕下方開啟的彈出面板，其中包含 Dimensions 標題、灰色提示，以及寬度和高度兩個輸入欄位" width="473" height="351">
<img src="/assets/fluidui/reference/popover-light.webp?theme=light" alt="Dimensions 按鈕下方開啟的彈出面板，其中包含 Dimensions 標題、灰色提示，以及寬度和高度兩個輸入欄位" width="473" height="351">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹中任何接受此項目的位置。

```go
func popoverExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Dimensions", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dimensions"}).ID("open"),
		// The popover opens beside its anchor; its children stack under the title.
		fluidui.NewPopover(fluidui.PopoverProps{
			Title:       "Dimensions",
			Description: "Set the size of the layer.",
			Options:     fluidui.PopoverOptions{AnchorID: "open", Align: fluidui.PopoverStart},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Width, 100%"}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Height, auto"})).ID("dimensions"))
}
```

## API

### NewPopover

```go
func NewPopover(props PopoverProps, children ...Element) Element
```

NewPopover 是錨定於 Options.AnchorID 的面板，由 Trigger 指定該面板的按鈕開啟。若設有 Title 或 Description，一般子項目會堆疊於其下方，間距為12px；使用 Bounds 放置的子項目會維持原位，其位置從面板角落起算。

### PopoverProps

```go
type PopoverProps struct {
	Title, Description string
	Options            PopoverOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### PopoverOptions

```go
type PopoverOptions struct {
	AnchorID          string
	Side              PopoverSide
	Align             PopoverAlign
	SideOffset        *float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
}
```

PopoverOptions 會相對於現有錨點定位彈出視窗。選項全為零值時，會保留手動設定的 Bounds。Side/Align 預設為 bottom/center，而 nil SideOffset 會使用4個邏輯像素；指向零值的指標則會移除間距。Start/end 會依循錨點的文字方向。Bounds.W 預設為288，自動高度會包住子項目，並保留17px 的底部內距。Flex 尺寸可以覆寫這些大小。Parent 預設為錨點的父項目；面板位置不受祖先元素的捲動裁切範圍限制。

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay 會顯示對話方塊或彈出面板、發出 OpenChange，並將焦點移至其第一個已啟用的子項目。關閉後會還原先前的焦點。對話方塊會將鍵盤焦點限制在其中。

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay 會關閉覆疊層及其中的任何巢狀覆疊層／選取器，而不會啟用其下方的控制項。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPopover`，並使用上方任一名稱。
