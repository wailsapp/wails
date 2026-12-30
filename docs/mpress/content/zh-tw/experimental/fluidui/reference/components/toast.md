---
title: "快顯通知"
description: "Toast 是短暫顯示在視窗角落的訊息，之後會自行消失。請在視窗中放置 NewToaster，再從程式碼將 Toast 加入其中，並可選擇提供「復原」之類的操作。"
slug: "experimental/fluidui/reference/components/toast"
sourcePath: "experimental/fluidui/reference/components/toast.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toast-dark.webp?theme=dark" alt="一個含有「儲存」和「失敗」按鈕的視窗，右下角有兩張快顯通知卡片：一張顯示「變更已儲存」，並有「復原」和「關閉」按鈕；另一張為紅色，顯示「無法儲存」" width="554" height="383">
<img src="/assets/fluidui/reference/toast-light.webp?theme=light" alt="一個含有「儲存」和「失敗」按鈕的視窗，右下角有兩張快顯通知卡片：一張顯示「變更已儲存」，並有「復原」和「關閉」按鈕；另一張為紅色，顯示「無法儲存」" width="554" height="383">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，您可以將其放在視窗樹狀結構中任何接受此項目的位置。

```go
func toastExample() fluidui.Element {
	var toaster *fluidui.Toaster
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
		fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
			_, _ = toaster.Add(fluidui.ToastOptions{Title: "Changes saved", Description: "Your profile was updated.",
				ActionLabel: "Undo", OnAction: func() {}})
		}}).ID("saved"),
		fluidui.NewButton("Fail", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: func() {
			_, _ = toaster.Add(fluidui.ToastOptions{Title: "Could not save", Description: "The server did not answer.", Variant: fluidui.Destructive})
		}}).ID("failed"),
		// Put the toaster last in the window's root, so toasts draw above everything else.
		fluidui.NewToaster(fluidui.ToasterOptions{Position: fluidui.ToastBottomRight}).ID("toaster").Into(&toaster))
}
```

## API

### NewToaster

```go
func NewToaster(options ToasterOptions) Element
```

NewToaster 會在視窗角落顯示通知。請將它直接放在根節點的最後，使快顯通知繪製在其同層項目上方；它在該處不占用空間。Options.ID 會由 id 取代。使用 Into 取得其\*Toaster，然後呼叫 Add。

### ToasterOptions

```go
type ToasterOptions struct {
	ID         string
	Position   ToastPosition
	MaxVisible int
}
```

### Toaster

```go
type Toaster struct {
	// contains filtered or unexported fields
}
```

#### 方法

```go
func (t *Toaster) Add(options ToastOptions) (string, error)
```

Add 會將實際通知加入佇列，並傳回其穩定 ID。滑鼠停留或鍵盤焦點位於通知上時，逾時計時會暫停。佇列中的項目只有在可見時才會計時。

```go
func (t *Toaster) Dismiss(id string) error
```

```go
func (t *Toaster) KeepFootClear(height float64)
```

當應用程式在視窗底部放置工具列時，KeepFootClear 會讓位於底部角落的快顯通知保持在視窗底部上方指定的距離。設為零會取消預留底部空間。

```go
func (t *Toaster) Root() *Widget
```

```go
func (t *Toaster) State() []ToastState
```


### ToastOptions

```go
type ToastOptions struct {
	ID, Title, Description string
	Variant                Variant
	Duration               time.Duration
	Persistent             bool
	ActionLabel            string
	OnAction               func()
	OnDismiss              func()
}
```

### ToastPosition

```go
type ToastPosition string
```

```go
const (
	ToastBottomRight ToastPosition = ""
	ToastBottomLeft  ToastPosition = "bottom-left"
	ToastTopRight    ToastPosition = "top-right"
	ToastTopLeft     ToastPosition = "top-left"
)
```

### UI.AddToaster

```go
func (ui *UI) AddToaster(options ToasterOptions) (*Toaster, error)
```

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToaster`。
