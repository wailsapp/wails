---
title: "상태 점"
description: "상태 점은 어떤 항목이 실행 중인지, 정상인지, 실패했는지 또는 오프라인인지 나타내는 작은 색상 점입니다. 색상만으로는 충분하지 않으므로 Label은 스크린 리더를 위해 상태의 이름을 지정하며 툴팁으로도 표시됩니다."
slug: "experimental/fluidui/reference/components/status-dot"
sourcePath: "experimental/fluidui/reference/components/status-dot.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/status-dot-dark.webp?theme=dark" alt="각각 색상 점과 레이블로 이루어진 네 행: Build running은 황색 점, Tests passed는 녹색 점, Deploy failed는 빨간색 점, Agent offline은 회색 점으로 표시됨" width="191" height="191">
<img src="/assets/fluidui/reference/status-dot-light.webp?theme=light" alt="각각 색상 점과 레이블로 이루어진 네 행: Build running은 황색 점, Tests passed는 녹색 점, Deploy failed는 빨간색 점, Agent offline은 회색 점으로 표시됨" width="191" height="191">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 이를 받는 창 트리의 어느 위치에나 배치할 수 있습니다.

```go
func statusDotExample() fluidui.Element {
	dot := func(id string, props fluidui.StatusDotProps, label string) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewStatusDot(props).ID(id), fluidui.NewText(label, fluidui.TextProps{}).ID(id+"-label")).ID(id + "-row")
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10},
		dot("running", fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}, "Build running"),
		dot("passed", fluidui.StatusDotProps{Tone: fluidui.ToneSuccess, Label: "Passed"}, "Tests passed"),
		dot("failed", fluidui.StatusDotProps{Tone: fluidui.ToneDestructive, Label: "Failed"}, "Deploy failed"),
		dot("offline", fluidui.StatusDotProps{Tone: fluidui.ToneMuted, Label: "Offline"}, "Agent offline"))
}
```

## API

### NewStatusDot

```go
func NewStatusDot(props StatusDotProps) Element
```

NewStatusDot은 props.Tone에 따라 색상이 지정되는 지름 8px의 원형 표시기입니다. 이 표시기가 설명하는 텍스트 옆에서 행을 기준으로 스스로 가운데 정렬됩니다. Into를 사용하여 해당 \*StatusDot에 접근하세요.

	var agent *fluidui.StatusDot
	fluidui.FlexRow(
		fluidui.NewStatusDot(fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}).Into(&agent),
		fluidui.Text("Claude Code"),
	).Gap(8)
	// when it finishes
	agent.SetPulse(false)
	agent.SetTone(fluidui.ToneSuccess)

### StatusDotProps

```go
type StatusDotProps struct {
	Tone Tone
	// Pulse fades the dot in and out, for something in progress. With
	// reduced motion the dot stays solid.
	Pulse bool
	Label string
}
```

StatusDotProps는 StatusDot을 구성합니다. Tone은 색상을 지정합니다. 실행 중인 에이전트에는 Pulse와 함께 ToneWarning을, 유휴 상태인 에이전트에는 ToneSuccess를, 오류에는 ToneDestructive를, 오프라인 상태에는 ToneMuted를 사용합니다. ToneNone도 흐린 색상입니다. Label은 점이 의미하는 바를 나타내지만 점 자체에는 표시되지 않으며, 접근 가능한 이름이자 툴팁입니다. Label이 없는 점은 장식 요소입니다.

### Tone

```go
type Tone string
```

Tone은 Variant와 독립적으로 컴포넌트에 지정하는 이름 있는 색상입니다. 예를 들어 Success 배지, Warning 알림, Purple 토글, Muted 텍스트에 사용합니다. 각 톤에는 활성 테마에서 선택되는 밝은 값과 어두운 값이 있습니다. 고유한 색상을 사용하려면 Element.Color를 사용하세요.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive는 각 스킨의 밝은 모드와 어두운 모드에서 Destructive 버튼에 적용되는 테마의 파괴적 작업 색상입니다. 실패한 작업의 StatusDot과 같은 오류 상태에 사용합니다. Variant Destructive만으로도 컨트롤에 이미 이러한 모양이 적용되므로 Tones에는 이 색상이 나열되지 않습니다.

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

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewStatusDot`을 실행하세요.
