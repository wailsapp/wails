---
title: "對話方塊"
description: "對話方塊是顯示在應用程式上方的視窗，關閉前會一直保持焦點。按鈕將它指定為 Trigger 即可開啟它；按下 Escape、關閉按鈕，或按下將它指定為 CloseTarget 的按鈕，都會將它關閉。按下對話方塊外部也會將它關閉，除非已設定 StayOpen。"
slug: "experimental/fluidui/reference/components/dialog"
sourcePath: "experimental/fluidui/reference/components/dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/dialog-dark.webp?theme=dark" alt="已開啟且標題為「編輯個人資料」的對話方塊，其中包含說明、文字輸入欄位和「完成」按鈕；下方是變暗的視窗，其中有開啟此對話方塊的「開啟對話方塊」按鈕" width="840" height="319">
<img src="/assets/fluidui/reference/dialog-light.webp?theme=light" alt="已開啟且標題為「編輯個人資料」的對話方塊，其中包含說明、文字輸入欄位和「完成」按鈕；下方是變暗的視窗，其中有開啟此對話方塊的「開啟對話方塊」按鈕" width="840" height="319">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回`Element`，可放在視窗樹中任何接受該項目的位置。

```go
func dialogExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open dialog", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dialog"}).ID("open"),
		fluidui.NewDialog(fluidui.DialogProps{
			Title:       "Edit profile",
			Description: "Make changes to your profile, then choose Done.",
			Options:     fluidui.DialogOptions{ContentID: "dialog-body"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(280)},
				fluidui.NewInput(fluidui.InputProps{Placeholder: "Your name"}).ID("name"),
				fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "dialog"})).ID("dialog-body")).ID("dialog"))
}
```

## API

### NewDialog

```go
func NewDialog(props DialogProps, children ...Element) Element
```

NewDialog 會在檢視區中置中。其一般子項目會形成垂直內容堆疊，間距為16px。ContentID 用於選取自訂內容容器；FooterID 會將指定名稱的頁尾保留在該堆疊之外。若未指定 FooterID，則最後一個子項目若為按鈕列，就會作為頁尾。ManualPosition 會依照所提供的 children 和 Bounds 來配置。

對話方塊的高度會配合其標題、內容和頁尾，最大為視窗高度減去16px 邊距。超過此高度後，內容會在 ID 為 ID::scroll 的捲動區域內捲動；該 ID 會成為 Options.ContentID，而標題和頁尾會保持固定。若在對話方塊上設定 Height，則改用該值設定高度。

### DialogProps

```go
type DialogProps struct {
	Title, Description string
	Options            DialogOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### DialogOptions

```go
type DialogOptions struct {
	ContentID      string
	FooterID       string
	ManualPosition bool
	// StayOpen ignores presses outside the dialog. Escape still closes it.
	StayOpen bool
}
```

DialogOptions 採用 shadcn 以檢視區為基準的置中配置。從640px 中斷點起，預設寬度上限為512px；低於此中斷點時，左右各保留16px 邊距。Height 包含標頭、子項目和選用的 FooterID flex 子項目。ContentID 可選擇性指定一個直接的 flex 或捲動區域子項目；它會填滿標頭與頁尾之間的空間，左右內距為24px，間距為16px。未自行設定 Height 的捲動區域會採用其所含內容的高度，而對話方塊會隨之增高，最大為視窗高度減去16px 邊距；超過此高度後，捲動區域會捲動，而標頭和頁尾會保持固定。若設定對話方塊的 Height、MinHeight、MaxHeight 或 Bounds 高度，則改用該值設定其高度。對話方塊開啟時，若其內容高度改變，會以中心為基準平滑過渡至新尺寸。子項目的座標從邊框內側開始計算，與側邊面板和警示對話方塊相同。ManualPosition 會保留所提供的 Bounds 和相對於祖先項目的座標。

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay 會顯示對話方塊或彈出式視窗、發出 OpenChange，並將焦點移至第一個已啟用的子項目。關閉後會還原先前的焦點。對話方塊會將鍵盤焦點限制在其中。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDialog`，並使用上述任一名稱。
