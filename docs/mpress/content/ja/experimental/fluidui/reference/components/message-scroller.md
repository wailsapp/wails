---
title: "メッセージスクローラー"
description: "メッセージスクローラーは、任意の要素をスクロール可能な履歴として保持するため、チャット内にメッセージ、マーカー、Markdown の返信を混在させることができます。古いメッセージを先頭に追加しても読んでいた位置を維持し、末尾に追加すると最新のメッセージに追従します。"
slug: "experimental/fluidui/reference/components/message-scroller"
sourcePath: "experimental/fluidui/reference/components/message-scroller.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-scroller-dark.webp?theme=dark" alt="Today マーカーの後にユーザーと CI からのメッセージが交互に並び、右側にスクロールバーがあるスクロール可能な履歴" width="810" height="526">
<img src="/assets/fluidui/reference/message-scroller-light.webp?theme=light" alt="Today マーカーの後にユーザーと CI からのメッセージが交互に並び、右側にスクロールバーがあるスクロール可能な履歴" width="810" height="526">
</figure>

## 例

上の画像を描画したコードを以下に示します。このコードは `Element` を返し、ウィンドウのツリーがそれを受け取れる任意の場所に配置できます。

```go
func messageScrollerExample() fluidui.Element {
	return fluidui.NewMessageScroller(fluidui.MessageScrollerOptions{
		Padding: fluidui.AllEdges(12),
		Flex:    &fluidui.FlexStyle{Height: fluidui.Px(340)},
		Messages: []fluidui.Element{
			fluidui.NewMarker("Today", fluidui.MarkerProps{}),
			fluidui.NewMessage("Did the build finish?", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
			fluidui.NewMessage("Yes, all 214 tests passed.", fluidui.MessageProps{Author: "CI", Initials: "CI"}),
			fluidui.NewMessage("Great, can you tag a release?", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
			fluidui.NewMessage("Tagged v2.4.0 and started the publish job.", fluidui.MessageProps{Author: "CI", Initials: "CI"}),
			fluidui.NewMessage("Thank you!", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
		},
	})
}
```

## API

### NewMessageScroller

```go
func NewMessageScroller(options MessageScrollerOptions) Element
```

NewMessageScroller は、メッセージの到着時にも読んでいた位置を維持する会話ビューです。Options.ID は id に置き換えられます。Into を使用すると、その \*MessageScroller にアクセスできます。

### MessageScrollerOptions

```go
type MessageScrollerOptions struct {
	ID, Parent    string
	Bounds        Rect
	Flex          *FlexStyle
	Gap           float64
	Padding       Edges
	Follow        bool
	TailThreshold float64
	// MaxWidth caps the message column, centred in the scroller, so lines stay
	// readable in a wide window. Padding is inside it; the scroll area and its
	// scroll bar still span the full width. Zero means no cap.
	MaxWidth float64
	Messages []Element
	OnChange func(MessageScrollerState)
}
```

MessageScrollerOptions は、保持された Elements の垂直方向の履歴を設定します。デフォルトでは先頭から表示します。Follow は最新のメッセージから表示を開始し、読者がスクロールして離れるまで受信コンテンツに追従します。末尾に到達すると追従を再開します。Gap のデフォルト値は 12 論理ピクセル、TailThreshold のデフォルト値は 2 です。

### UI.AddMessageScroller

```go
func (ui *UI) AddMessageScroller(options MessageScrollerOptions) (*MessageScroller, error)
```

### MessageScroller

```go
type MessageScroller struct {
	// contains filtered or unexported fields
}
```

MessageScroller は、最初に表示されているメッセージを基準にリフローを固定します。そのため、履歴の先頭への追加やサイズ変更を行っても、すべてのリフローを末尾に固定するのではなく、読んでいた位置が維持されます。コンテンツを変更した後は UI.Layout を呼び出してください。

#### メソッド

```go
func (s *MessageScroller) Append(messages ...Element) error
```

```go
func (s *MessageScroller) JumpToLatest()
```

```go
func (s *MessageScroller) Prepend(messages ...Element) error
```

```go
func (s *MessageScroller) Root() *Widget
```

```go
func (s *MessageScroller) ScrollToMessage(id string) error
```

ScrollToMessage は、可能な場合にメッセージの上端をビューポートに揃えます。この要求は、末尾または先頭への追加後に予定されているレイアウトでも維持されます。

```go
func (s *MessageScroller) SetFollow(enabled bool)
```

SetFollow は追従を有効または無効にします。明示的に有効にすると最新位置へ移動し、無効にしても現在の閲覧位置は変わりません。

```go
func (s *MessageScroller) State() MessageScrollerState
```


ターミナルでこの API を読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessageScroller` を実行します。
