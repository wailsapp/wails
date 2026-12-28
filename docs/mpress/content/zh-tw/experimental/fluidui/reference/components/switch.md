---
title: "切換開關"
description: "切換開關是一種會立即生效的開啟或關閉設定，就像電燈開關一樣。"
slug: "experimental/fluidui/reference/components/switch"
sourcePath: "experimental/fluidui/reference/components/switch.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/switch-dark.webp?theme=dark" alt="一個標示為「飛航模式」且處於關閉狀態的切換開關、一行顯示「飛航模式已關閉」的文字，以及另一個標示為「Wi-Fi」且處於開啟狀態的切換開關" width="243" height="173">
<img src="/assets/fluidui/reference/switch-light.webp?theme=light" alt="一個標示為「飛航模式」且處於關閉狀態的切換開關、一行顯示「飛航模式已關閉」的文字，以及另一個標示為「Wi-Fi」且處於開啟狀態的切換開關" width="243" height="173">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，你可以將其放在視窗樹中任何接受該值的位置。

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

SwitchProps 是 Switch（用於設定的開啟／關閉切換開關）的屬性。它們是 CheckboxProps，因此 Checked、Disabled、Invalid 和 OnChange 的含義相同；切換開關會忽略 Indeterminate。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSwitch`，並使用上方的任一名稱。
