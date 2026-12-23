---
title: "浮动通知"
description: "Toast 是一种短暂显示在窗口角落、随后自动消失的消息。请在窗口中放置一个 NewToaster，然后通过代码向其中添加 Toast，并可选择提供“撤销”等操作。"
slug: "experimental/fluidui/reference/components/toast"
sourcePath: "experimental/fluidui/reference/components/toast.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toast-dark.webp?theme=dark" alt="一个带有“保存”和“失败”按钮的窗口，右下角有两张浮动通知卡片：一张显示“更改已保存”，带有“撤销”和“关闭”按钮；另一张为红色，显示“无法保存”" width="554" height="383">
<img src="/assets/fluidui/reference/toast-light.webp?theme=light" alt="一个带有“保存”和“失败”按钮的窗口，右下角有两张浮动通知卡片：一张显示“更改已保存”，带有“撤销”和“关闭”按钮；另一张为红色，显示“无法保存”" width="554" height="383">
</figure>

## 示例

以上图片由这段代码绘制。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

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

NewToaster 在窗口的一角显示通知。请将它直接放在根节点的最后，使浮动通知绘制在其同级节点之上；它在那里不占用空间。Options.ID 会被 id 替换。使用 Into 获取其\*Toaster，然后调用 Add。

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

Add 将一条实际通知加入队列，并返回其稳定 ID。鼠标悬停或键盘焦点位于通知上时，超时计时会暂停。队列中的条目仅在可见时才会计时。

```go
func (t *Toaster) Dismiss(id string) error
```

```go
func (t *Toaster) KeepFootClear(height float64)
```

KeepFootClear 让位于底部一角的浮动通知与窗口底部保持指定距离，为应用程序放置在该处的栏留出空间。设为零即可不再为底部留出空间。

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

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToaster`，并使用上面的任意名称。
