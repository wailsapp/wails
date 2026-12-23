---
title: "메시지 스크롤러"
description: "메시지 스크롤러는 모든 요소를 스크롤 가능한 기록으로 유지하므로 채팅에 메시지, 마커, Markdown 답글을 함께 표시할 수 있습니다. 이전 메시지를 앞에 추가할 때 독자의 위치를 유지하고, 새 메시지를 뒤에 추가할 때는 가장 최근 메시지를 따라갑니다."
slug: "experimental/fluidui/reference/components/message-scroller"
sourcePath: "experimental/fluidui/reference/components/message-scroller.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-scroller-dark.webp?theme=dark" alt="오늘 마커 뒤에 사용자와 CI의 메시지가 번갈아 표시되고 오른쪽에 스크롤 막대가 있는 스크롤 기록" width="810" height="526">
<img src="/assets/fluidui/reference/message-scroller-light.webp?theme=light" alt="오늘 마커 뒤에 사용자와 CI의 메시지가 번갈아 표시되고 오른쪽에 스크롤 막대가 있는 스크롤 기록" width="810" height="526">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 어느 위치에나 배치할 수 있습니다.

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

NewMessageScroller는 메시지가 도착해도 독자의 위치를 유지하는 대화 뷰입니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*MessageScroller에 접근하세요.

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

MessageScrollerOptions는 유지되는 Elements의 세로 기록을 구성합니다. 기본적으로 맨 위에서 시작합니다. Follow는 최신 메시지에서 시작하여 독자가 스크롤로 벗어날 때까지 새로 들어오는 콘텐츠를 따라가며, 기록의 끝에 도달하면 다시 따라가기 시작합니다. Gap의 기본값은 12 논리 픽셀이고 TailThreshold의 기본값은 2입니다.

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

MessageScroller는 리플로를 처음 보이는 메시지에 고정합니다. 따라서 기록을 앞에 추가하거나 크기를 조정해도 모든 리플로를 맨 아래에 고정하지 않고 독자의 위치를 유지합니다. 콘텐츠를 변경한 후 UI.Layout을 호출하세요.

#### 메서드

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

ScrollToMessage는 가능한 경우 메시지의 위쪽을 뷰포트에 맞춥니다. 이 요청은 뒤나 앞에 메시지를 추가한 후 예정된 레이아웃에서도 유지됩니다.

```go
func (s *MessageScroller) SetFollow(enabled bool)
```

SetFollow는 따라가기를 활성화하거나 비활성화합니다. 명시적으로 활성화하면 최신 메시지로 이동하고, 비활성화하면 현재 읽기 위치를 변경하지 않습니다.

```go
func (s *MessageScroller) State() MessageScrollerState
```


터미널에서 이 API를 확인하려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessageScroller`을 실행하세요.
