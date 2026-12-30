---
title: "警示對話方塊"
description: "警示對話方塊會要求使用者確認無法復原的操作。它是強制回應式對話方塊，會忽略外部的點擊；當 CancelID 指定其「取消」按鈕時，焦點會置於該按鈕，避免按下 Enter 時意外確認。"
slug: "experimental/fluidui/reference/components/alert-dialog"
sourcePath: "experimental/fluidui/reference/components/alert-dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark" alt="開啟的警示對話方塊詢問「要刪除此專案嗎？」，並警告此操作無法復原，提供「取消」與「刪除」按鈕；背景是變暗的視窗，其中有「刪除專案」按鈕" width="840" height="324">
<img src="/assets/fluidui/reference/alert-dialog-light.webp?theme=light" alt="開啟的警示對話方塊詢問「要刪除此專案嗎？」，並警告此操作無法復原，提供「取消」與「刪除」按鈕；背景是變暗的視窗，其中有「刪除專案」按鈕" width="840" height="324">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回`Element`，可放在視窗樹中任何接受此值的位置。

```go
func alertDialogExample() fluidui.Element {
	status := fluidui.NewText("Project kept", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Delete project", fluidui.ButtonProps{Variant: fluidui.Destructive, Trigger: "confirm"}),
		status,
		// Cancel gets the focus first, so Enter never confirms by accident.
		fluidui.NewAlertDialog(fluidui.AlertDialogProps{
			Title:       "Delete this project?",
			Description: "This removes all 14 files and cannot be undone.",
			Options:     fluidui.AlertDialogOptions{CancelID: "cancel", FooterID: "confirm-footer"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Cancel", fluidui.ButtonProps{Variant: fluidui.Outline, CloseTarget: "confirm"}).ID("cancel"),
				fluidui.NewButton("Delete", fluidui.ButtonProps{Variant: fluidui.Destructive, CloseTarget: "confirm",
					OnClick: func() { status.Widget.Text = "Project deleted" }})).ID("confirm-footer")).ID("confirm"))
}
```

## API

### NewAlertDialog

```go
func NewAlertDialog(props AlertDialogProps, children ...Element) Element
```

NewAlertDialog 是由標題、說明和按鈕組成的確認對話方塊。若未指定 FooterID，唯一的一列會作為頁尾，最後一列若由按鈕組成也會作為頁尾；未指定列的按鈕則會自成一列。請參閱 AlertDialog。

### AlertDialogProps

```go
type AlertDialogProps struct {
	Title, Description string
	Options            AlertDialogOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### AlertDialogOptions

```go
type AlertDialogOptions struct {
	Small    bool
	CancelID string
	FooterID string
}
```

AlertDialogOptions 用於設定確認用的強制回應視窗。CancelID 會識別接收初始焦點的已啟用子孫元素，不受插入順序影響。若沒有可用的取消控制項，強制回應視窗本身會接收焦點。按鈕可使用 CloseTarget 將其關閉。按下外部區域的指標絕不會將其關閉。FooterID 可選擇性地指定一個直接的 FlexKind 子元素；其響應式排列方式與 AlertDialogFooter 相同。Small 使用 shadcn 緊湊且置中的320px 變體。

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay 會顯示對話方塊或彈出式視窗、發出 OpenChange，並將焦點置於第一個已啟用的子元素。關閉後會還原先前的焦點。對話方塊會將鍵盤焦點限制在其中。

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay 會關閉浮動層及其中任何巢狀浮動層或選取元件，且不會啟用其下方的控制項。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlertDialog`，並使用上述任一名稱。
