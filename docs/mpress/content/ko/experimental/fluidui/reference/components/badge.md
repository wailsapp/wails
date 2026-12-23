---
title: "배지"
description: "배지는 상태나 개수처럼 한두 단어로 항목을 표시하는 작은 알약 모양의 요소입니다. Variant는 모양을 정하고, tone은 의미에 따라 색상을 지정합니다."
slug: "experimental/fluidui/reference/components/badge"
sourcePath: "experimental/fluidui/reference/components/badge.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/badge-dark.webp?theme=dark" alt="Default, Secondary, Outline, Destructive 배지 4개가 한 줄에 있고, 그 아래 줄에는 색조가 적용된 배지 3개가 있습니다. Shipped는 녹색, In review는 황색, Beta는 보라색입니다." width="485" height="134">
<img src="/assets/fluidui/reference/badge-light.webp?theme=light" alt="Default, Secondary, Outline, Destructive 배지 4개가 한 줄에 있고, 그 아래 줄에는 색조가 적용된 배지 3개가 있습니다. Shipped는 녹색, In review는 황색, Beta는 보라색입니다." width="485" height="134">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 어느 위치에나 넣을 수 있습니다.

```go
func badgeExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Default", fluidui.Default),
			fluidui.NewBadge("Secondary", fluidui.Secondary),
			fluidui.NewBadge("Outline", fluidui.Outline),
			fluidui.NewBadge("Destructive", fluidui.Destructive)),
		// A tone colours a badge by what it means, in light and dark themes alike.
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Shipped", fluidui.Secondary).Tone(fluidui.ToneSuccess),
			fluidui.NewBadge("In review", fluidui.Secondary).Tone(fluidui.ToneWarning),
			fluidui.NewBadge("Beta", fluidui.Secondary).Tone(fluidui.TonePurple)))
}
```

## API

### NewBadge

```go
func NewBadge(text string, variant Variant) Element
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

### Tone

```go
type Tone string
```

Tone은 Variant와 독립적으로 컴포넌트에 지정하는 이름 있는 색상입니다. 예를 들어 Success 배지, Warning 알림, Purple 토글, Muted 텍스트에 사용합니다. 각 tone에는 활성 테마에서 선택되는 밝은 값과 어두운 값이 있습니다. 원하는 색상을 사용하려면 Element.Color를 사용하세요.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive는 각 스킨의 밝은 모드와 어두운 모드에서 Destructive 버튼에 사용되는 테마의 파괴적 작업 색상입니다. 실패한 작업의 StatusDot과 같은 오류 상태에 사용합니다. Variant Destructive만으로도 컨트롤에 이 모양을 적용할 수 있으므로 Tones에는 이 값이 포함되지 않습니다.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted는 각 스킨의 밝은 모드와 어두운 모드에서 사용하는, 비교적 차분한 테마 텍스트 색상입니다. 텍스트와 타이포그래피용이며 컨트롤에 적용할 강조 색상은 없습니다.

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

### Element.Tone

```go
func (e Element) Tone(t Tone) Element
```

Tone은 이름 있는 강조 색상으로 요소의 색상을 변경합니다. Badge, Button, Toggle, ToggleGroup, Alert, Checkbox, Switch, Radio, Slider, Progress, Text, Typography가 이를 따릅니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용해 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBadge`을 실행하세요.
