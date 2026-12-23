---
title: "알림"
description: "알림은 제목, 설명, 닫기 컨트롤로 구성된 메시지 카드입니다. 심각도마다 고유한 색상과 기호가 지정되므로 색상에만 의존하지 않습니다."
slug: "experimental/fluidui/reference/components/notification"
sourcePath: "experimental/fluidui/reference/components/notification.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/notification-dark.webp?theme=dark" alt="세로로 쌓인 알림 카드 3개: 정보 알림인 업데이트 준비 완료, 성공 알림인 업로드 완료, 경고 알림인 저장 공간 부족. 각 카드에는 기호와 닫기 버튼이 있음" width="644" height="390">
<img src="/assets/fluidui/reference/notification-light.webp?theme=light" alt="세로로 쌓인 알림 카드 3개: 정보 알림인 업데이트 준비 완료, 성공 알림인 업로드 완료, 경고 알림인 저장 공간 부족. 각 카드에는 기호와 닫기 버튼이 있음" width="644" height="390">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디든 배치할 수 있습니다.

```go
func notificationExample() fluidui.Element {
	status := fluidui.NewText("Nothing dismissed yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(420)},
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Update ready", Description: "Restart to finish installing version 3.2.",
			Severity:  fluidui.ToneInfo,
			OnDismiss: func() { status.Widget.Text = "Dismissed" }}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Upload finished", Description: "12 photos were added to Holiday.", Severity: fluidui.ToneSuccess}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Storage almost full", Description: "You have used 95% of your space.", Severity: fluidui.ToneWarning}),
		status)
}
```

## API

### NewNotification

```go
func NewNotification(props NotificationProps) Element
```

NewNotification은 어떤 작업의 결과를 인라인으로 알려 주는 알림으로, 심각도를 나타내는 기호와 알림을 닫는 버튼을 포함합니다. 계속 표시되는 Alert와 달리 닫을 수 있습니다. Dismiss는 레이아웃과 히트 테스트에서 알림을 숨기고, 일반적인 버튼 활성화를 통해 OnDismiss를 한 번 호출합니다.

### NotificationProps

```go
type NotificationProps struct {
	Title, Description string
	Severity           Tone
	OnDismiss          func()
}
```

NotificationProps는 알림에 표시할 내용을 정의합니다. Severity에는 ToneInfo(0 값도 정보로 표시됨), ToneSuccess, ToneWarning 또는 오류를 나타내는 ToneDestructive를 사용합니다. 심각도는 고유한 색상과 기호로 표시되므로 색상에만 의존하지 않습니다.

### Tone

```go
type Tone string
```

Tone은 Variant와 독립적으로 컴포넌트에 지정하는 이름 있는 색상입니다. 예를 들어 Success 배지, Warning 알림, Purple 토글, Muted 텍스트에 사용합니다. 각 톤에는 밝은 값과 어두운 값이 있으며 활성 테마에서 선택됩니다. 직접 지정한 색상을 사용하려면 Element.Color를 사용하세요.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive는 각 스킨의 밝은 모드와 어두운 모드에서 Destructive 버튼에 사용되는 테마의 파괴적 동작 색상입니다. 실패한 작업의 StatusDot 같은 오류 상태에 사용합니다. Variant Destructive만으로도 컨트롤에 이 모양이 적용되므로 Tones에는 포함되지 않습니다.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted는 각 스킨의 밝은 모드와 어두운 모드에서 사용하는 테마의 차분한 텍스트 색상입니다. 텍스트와 타이포그래피에 사용하며, 컨트롤에 적용할 강조 색상은 없습니다.

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNotification`을 실행하세요.
