---
title: "스위치"
description: "스위치는 전등 스위치처럼 즉시 적용되는 켜기 또는 끄기 설정입니다."
slug: "experimental/fluidui/reference/components/switch"
sourcePath: "experimental/fluidui/reference/components/switch.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/switch-dark.webp?theme=dark" alt="꺼져 있는 비행기 모드 스위치, 비행기 모드가 꺼져 있다는 문구, 켜져 있는 두 번째 Wi-Fi 스위치" width="243" height="173">
<img src="/assets/fluidui/reference/switch-light.webp?theme=light" alt="꺼져 있는 비행기 모드 스위치, 비행기 모드가 꺼져 있다는 문구, 켜져 있는 두 번째 Wi-Fi 스위치" width="243" height="173">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 배치할 수 있습니다.

```go
func switchExample() fluidui.Element {
	status := fluidui.NewText("Airplane mode is off", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 10, AlignItems: fluidui.AlignCenter},
			fluidui.NewSwitch(fluidui.SwitchProps{
				OnChange: func(on bool) {
					if on {
						status.Widget.Text = "Airplane mode is on"
					} else {
						status.Widget.Text = "Airplane mode is off"
					}
				},
			}).ID("airplane"),
			fluidui.NewLabel("Airplane mode").For("airplane")),
		status,
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 10, AlignItems: fluidui.AlignCenter},
			fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("wifi"),
			fluidui.NewLabel("Wi-Fi").For("wifi")))
}
```

## API

### NewSwitch

```go
func NewSwitch(props SwitchProps) Element
```

### SwitchProps

```go
type SwitchProps = CheckboxProps
```

SwitchProps는 설정을 켜고 끄는 스위치인 Switch의 props입니다. CheckboxProps이므로 Checked, Disabled, Invalid 및 OnChange의 의미도 동일합니다. 스위치는 Indeterminate를 무시합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSwitch`을 실행하세요.
