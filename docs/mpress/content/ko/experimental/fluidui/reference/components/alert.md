---
title: "알림"
description: "알림은 제목, 설명, 아이콘과 함께 독자에게 정보를 전달하는 페이지 내 배너입니다. 파괴적 변형은 오류에 사용합니다."
slug: "experimental/fluidui/reference/components/alert"
sourcePath: "experimental/fluidui/reference/components/alert.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dark.webp?theme=dark" alt="테두리가 있는 배너 두 개: 설명이 포함된 변경 사항 저장 완료 배너와 빨간색 파괴적 스타일의 연결 실패 배너" width="828" height="296">
<img src="/assets/fluidui/reference/alert-light.webp?theme=light" alt="테두리가 있는 배너 두 개: 설명이 포함된 변경 사항 저장 완료 배너와 빨간색 파괴적 스타일의 연결 실패 배너" width="828" height="296">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 이를 받는 창 트리의 어느 위치에나 넣을 수 있습니다.

```go
func alertExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewAlert("Changes saved", fluidui.AlertProps{Description: "Your profile is up to date.", Icon: "info"}),
		fluidui.NewAlert("Could not connect", fluidui.AlertProps{
			Description: "Check your network and try again.", Icon: "info", Variant: fluidui.Destructive}))
}
```

## API

### NewAlert

```go
func NewAlert(title string, props AlertProps) Element
```

### AlertProps

```go
type AlertProps struct {
	Description, Icon string
	Variant           Variant
}
```

### Variant

```go
type Variant string
```

Variant는 컨트롤의 모양을 선택합니다. 0 값은 Default와 같습니다.

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlert`을 실행하세요.
