---
title: "按住以確認"
description: "「按住以確認」按鈕可防止誤觸破壞性操作：使用者必須使用指標裝置或 Enter、Space 鍵按住按鈕，直到進度填滿為止。提早放開即會取消。"
slug: "experimental/fluidui/reference/components/hold-to-confirm"
sourcePath: "experimental/fluidui/reference/components/hold-to-confirm.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark" alt="紅色的「刪除專案」按鈕，下方顯示「按住以刪除」文字" width="263" height="137">
<img src="/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light" alt="紅色的「刪除專案」按鈕，下方顯示「按住以刪除」文字" width="263" height="137">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹中任何接受此類項目的位置。

```go
func holdToConfirmExample() fluidui.Element {
	status := fluidui.NewText("Press and hold to delete", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewHoldToConfirm("Delete project", fluidui.HoldToConfirmProps{
			Variant:   fluidui.Destructive,
			Duration:  1500 * time.Millisecond,
			OnConfirm: func() { status.Widget.Text = "Project deleted" },
			OnCancel:  func() { status.Widget.Text = "Released too soon, nothing deleted" },
		}),
		status)
}
```

## API

### NewHoldToConfirm

```go
func NewHoldToConfirm(text string, props HoldToConfirmProps) Element
```

NewHoldToConfirm 會建立具有按住確認行為的精簡按鈕。按鈕會以其可見文字作為無障礙名稱，並加入使用指標裝置、鍵盤及輔助技術啟用按鈕的操作說明。

產生的狀態由內部管理；請只掛載 Element 一次，並在 UI goroutine 上呼叫控制器方法。使用 Into 存取其\*HoldToConfirm。

### HoldToConfirmProps

```go
type HoldToConfirmProps struct {
	Variant     Variant
	Disabled    bool
	Duration    time.Duration
	Description string
	OnConfirm   func()
	OnCancel    func()
}
```

HoldToConfirmProps 用於設定只有在持續按住後才會完成的破壞性或後果重大的操作。

Duration 預設為1.5秒。零或負值會選用預設值；正值的持續時間則會完全依照所提供的值使用。持續時間結束後，每次按住操作會執行一次 OnConfirm。如果在完成前放開指標裝置或將其移出控制項、放開相符的按鍵、焦點移開，或控制項變為停用、隱藏或載入中，OnCancel 會執行一次。

Description 會覆寫無障礙描述。產生的描述會同時說明按住的持續時間和取消行為。

### HoldToConfirm

```go
type HoldToConfirm struct {
	// contains filtered or unexported fields
}
```

HoldToConfirm 是保留式操作。Element 會掛載它；Progress 和 Holding 會公開即時狀態，供應用程式和測試使用。指標裝置和鍵盤的按住操作共用同一個 UI.AnimationTime 時鐘，因此兩者都會在設定的持續時間到達時準確完成。

指標裝置：在控制項內按住；移出其邊界或提早放開都會取消。鍵盤：將焦點移至該控制項並按住 Enter 或 Space；放開相符的按鍵即會取消。失去焦點、停用以及上層元素隱藏也會取消。

按住時，視覺回饋會由左至右填滿按鈕，並顯示已經過的百分比。啟用 UI.ReducedMotion 時，填滿進度會以八分之一為單位跳動，而非連續移動，但按住的持續時間和完成門檻不變。每次取消按住操作後，都會短暫顯示「已取消」狀態。透過輔助技術啟用時，也會啟動相同的按住計時器，而不會略過此步驟。

#### 方法

```go
func (h *HoldToConfirm) Holding() bool
```

Holding 會回報目前是否有指標裝置或鍵盤的按住操作正在進行。

```go
func (h *HoldToConfirm) Progress() float64
```

Progress 會傳回目前的按住比例，範圍為\[0, 1]。操作確認時會達到一，放開或取消後則會回到零。

```go
func (h *HoldToConfirm) Root() *Widget
```

Root 會傳回保留的按鈕小工具。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoldToConfirm`。
