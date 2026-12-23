---
title: "마커"
description: "마커는 채팅을 구분하는 레이블이 있는 선으로, 날짜 제목이나 읽지 않은 메시지가 시작되는 위치 등을 나타냅니다."
slug: "experimental/fluidui/reference/components/marker"
sourcePath: "experimental/fluidui/reference/components/marker.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/marker-dark.webp?theme=dark" alt="메시지 위에는 오늘 마커가 있고, 아래에는 새 활동이 여기서 시작된다는 안내와 함께 읽지 않은 메시지 마커가 있음" width="828" height="271">
<img src="/assets/fluidui/reference/marker-light.webp?theme=light" alt="메시지 위에는 오늘 마커가 있고, 아래에는 새 활동이 여기서 시작된다는 안내와 함께 읽지 않은 메시지 마커가 있음" width="828" height="271">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 모든 위치에 넣을 수 있습니다.

```go
func markerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewMarker("Today", fluidui.MarkerProps{}),
		fluidui.NewMessage("Let's pick this up tomorrow.", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}).ID("message"),
		fluidui.NewMarker("Unread messages", fluidui.MarkerProps{Unread: true, Description: "New activity starts here."}))
}
```

## API

### NewMarker

```go
func NewMarker(text string, props MarkerProps) Element
```

### MarkerProps

```go
type MarkerProps struct {
	Description string
	Unread      bool
}
```

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarker`을 실행하세요.
