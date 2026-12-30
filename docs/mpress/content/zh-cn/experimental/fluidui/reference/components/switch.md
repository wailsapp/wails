---
title: "开关"
description: "开关是一种立即生效的开启或关闭设置，类似于电灯开关。"
slug: "experimental/fluidui/reference/components/switch"
sourcePath: "experimental/fluidui/reference/components/switch.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/switch-dark.webp?theme=dark" alt="一个标有“飞行模式”且处于关闭状态的开关、一行显示“飞行模式已关闭”的文字，以及另一个标有“Wi-Fi”且处于开启状态的开关" width="243" height="173">
<img src="/assets/fluidui/reference/switch-light.webp?theme=light" alt="一个标有“飞行模式”且处于关闭状态的开关、一行显示“飞行模式已关闭”的文字，以及另一个标有“Wi-Fi”且处于开启状态的开关" width="243" height="173">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，可以放在窗口树中任何接受该类型的位置。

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

SwitchProps 是 Switch（用于控制设置的开关）的属性。它们就是 CheckboxProps，因此 Checked、Disabled、Invalid 和 OnChange 的含义相同；开关会忽略 Indeterminate。

要在终端中查看此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSwitch`。
