---
title: "側邊面板"
description: "側邊面板會從視窗的一側滑入，用於設定等次要工作，而頁面仍保留在其後方。它是模態面板，可按 Escape 鍵、使用關閉按鈕或點選面板外部來關閉。"
slug: "experimental/fluidui/reference/components/sheet"
sourcePath: "experimental/fluidui/reference/components/sheet.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sheet-dark.webp?theme=dark" alt="變暗的視窗上方開啟了一個位於右側、標題為「設定」的側邊面板，其中包含說明、顯示名稱輸入欄位、已開啟的電子郵件通知開關，以及「儲存變更」按鈕" width="475" height="475">
<img src="/assets/fluidui/reference/sheet-light.webp?theme=light" alt="變暗的視窗上方開啟了一個位於右側、標題為「設定」的側邊面板，其中包含說明、顯示名稱輸入欄位、已開啟的電子郵件通知開關，以及「儲存變更」按鈕" width="475" height="475">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，你可以將其放在視窗樹中任何可接受此物件的位置。

```go
func sheetExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open settings", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "settings"}).ID("open"),
		// The children stack under the title and scroll if they need to; a last
		// row of buttons stays at the foot.
		fluidui.NewSheet(fluidui.SheetProps{
			Title:       "Settings",
			Description: "Change how the app looks and behaves.",
			Options:     fluidui.SheetOptions{Side: fluidui.SheetRight, Extent: 320},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Display name"}),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
				fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify"),
				fluidui.NewText("Email notifications", fluidui.TextProps{})),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Save changes", fluidui.ButtonProps{CloseTarget: "settings"}).ID("save"))).ID("settings"))
}
```

## API

### NewSheet

```go
func NewSheet(props SheetProps, children ...Element) Element
```

NewSheet 是一個從視窗邊緣滑入的面板。一般子項目會堆疊在標題和說明下方，間距為16px；若其高度超過可用空間，便可捲動。若最後一個子項目是一列按鈕，或是 FooterID 所指定的子項目，該子項目會成為面板底部的頁尾。將捲動區域命名為 Options.ContentID，即可自行排列內容；也可以使用 Bounds 放置子項目，以精確指定其位置。

### SheetProps

```go
type SheetProps struct {
	Title, Description string
	Options            SheetOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### SheetOptions

```go
type SheetOptions struct {
	Side     SheetSide
	Extent   float64
	FooterID string
	// ContentID names a direct ScrollArea child that the sheet gives the room under
	// its header and above its footer. What it holds is laid out across the sheet,
	// and scrolls when it is taller than that room.
	ContentID string
	// StayOpen ignores presses outside the sheet. Escape still closes it.
	StayOpen bool
}
```

SheetOptions 控制錨定於檢視區的模態面板。Side 預設為右側。Extent 是選用的寬度（左側／右側）或高度（頂端／底端）；設為零時，會使用 shadcn 的響應式側邊寬度，或水平側邊面板的內容高度。FooterID 可選擇指定一個直接的 FlexKind 子項目。其子項目會以8px 的間距垂直排列，頁尾與側邊面板邊緣保持16px 的距離。Text 和 Content 分別提供標題與說明；若要使用自訂的頁首子項目，請省略這兩者。一般子項目的座標從單一邊框內側開始計算。

### SheetSide

```go
type SheetSide string
```

SheetSide 是側邊面板所附著的檢視區邊緣。

```go
const (
	SheetRight  SheetSide = "right"
	SheetLeft   SheetSide = "left"
	SheetTop    SheetSide = "top"
	SheetBottom SheetSide = "bottom"
)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay 會顯示對話方塊或彈出式面板、發出 OpenChange，並將焦點移至第一個已啟用的子項目。關閉後會還原先前的焦點。對話方塊會將鍵盤焦點限制在其中。

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay 會關閉覆疊層及其所有巢狀覆疊層／選取控制項，且不會啟用其下方的控制項。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSheet`，並使用上方任一名稱。
