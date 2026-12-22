---
title: "トースト"
description: "トーストはウィンドウの隅に短時間表示され、その後自動的に消えるメッセージです。ウィンドウに NewToaster を配置し、コードからそのトースターにトーストを追加します。必要に応じて、Undo などのアクションを指定できます。"
slug: "experimental/fluidui/reference/components/toast"
sourcePath: "experimental/fluidui/reference/components/toast.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toast-dark.webp?theme=dark" alt="保存ボタンと失敗ボタンがあるウィンドウ。その右下隅には、元に戻すボタンと閉じるボタンが付いた「変更を保存しました」と、赤色の「保存できませんでした」という2枚のトーストカードが表示されている" width="554" height="383">
<img src="/assets/fluidui/reference/toast-light.webp?theme=light" alt="保存ボタンと失敗ボタンがあるウィンドウ。その右下隅には、元に戻すボタンと閉じるボタンが付いた「変更を保存しました」と、赤色の「保存できませんでした」という2枚のトーストカードが表示されている" width="554" height="383">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウのツリーでこれを受け取れる任意の場所に配置できます。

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

NewToaster は、ウィンドウの隅に通知を表示します。トーストが兄弟要素より手前に描画されるように、ルートの末尾へ直接配置してください。この場所ではスペースを占有しません。Options.ID は id に置き換えられます。Into を使用してその \*Toaster を取得してから、Add を呼び出します。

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

#### メソッド

```go
func (t *Toaster) Add(options ToastOptions) (string, error)
```

Add は実際の通知をキューに追加し、その通知の固定 ID を返します。ポインターが通知上にある間、またはキーボードフォーカスが通知にある間は、タイムアウトが一時停止します。キュー内の項目は、表示されている間だけ経過時間が進みます。

```go
func (t *Toaster) Dismiss(id string) error
```

```go
func (t *Toaster) KeepFootClear(height float64)
```

KeepFootClear は、アプリケーションがウィンドウ下部に配置したバーのために、下隅のトーストをウィンドウ下端から指定した距離だけ上に保ちます。ゼロを指定すると、下端の領域を再び使用できます。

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

この API をターミナルで読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToaster` を実行します。
