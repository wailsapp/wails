---
title: "訊息捲動器"
description: "訊息捲動器會將任意元素保留為可捲動的歷史記錄，讓聊天內容能混合訊息、標記和 Markdown 回覆。在前置加入較舊的訊息時，它會維持讀者目前的位置；在後置加入訊息時，則會跟隨最新訊息。"
slug: "experimental/fluidui/reference/components/message-scroller"
sourcePath: "experimental/fluidui/reference/components/message-scroller.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-scroller-dark.webp?theme=dark" alt="可捲動的歷史記錄，先顯示「今天」標記，接著交替顯示來自使用者與 CI 的訊息，右側有捲軸" width="810" height="526">
<img src="/assets/fluidui/reference/message-scroller-light.webp?theme=light" alt="可捲動的歷史記錄，先顯示「今天」標記，接著交替顯示來自使用者與 CI 的訊息，右側有捲軸" width="810" height="526">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，您可以將其放在視窗樹中任何可接受此物件的位置。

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

NewMessageScroller 是一個會在訊息陸續抵達時維持讀者位置的對話。Options.ID 會由 id 取代。使用 Into 來存取其\*MessageScroller。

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

MessageScrollerOptions 用來設定由保留的 Element 組成的垂直歷史記錄。預設會從頂端開始。Follow 會從最新訊息開始，並持續跟隨傳入的內容，直到讀者捲動離開；到達尾端時會恢復跟隨。Gap 預設為12邏輯像素，TailThreshold 預設為2。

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

MessageScroller 會以第一則可見訊息作為重排錨點。因此，前置加入歷史記錄和調整大小時會維持讀者的位置，而不會在每次重排時都錨定到底部。變更內容後，請呼叫 UI.Layout。

#### 方法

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

在可行的情況下，ScrollToMessage 會將訊息頂端對齊檢視區。即使在後置或前置加入內容後即將進行版面配置，此要求仍會保留。

```go
func (s *MessageScroller) SetFollow(enabled bool)
```

SetFollow 可啟用或停用跟隨。明確啟用時會移至最新訊息；停用時則不會變更目前的閱讀位置。

```go
func (s *MessageScroller) State() MessageScrollerState
```


若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessageScroller`。
