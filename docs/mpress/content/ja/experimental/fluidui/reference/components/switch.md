---
title: "スイッチ"
description: "スイッチは、照明のスイッチのように、変更がすぐに反映されるオン／オフ設定です。"
slug: "experimental/fluidui/reference/components/switch"
sourcePath: "experimental/fluidui/reference/components/switch.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/switch-dark.webp?theme=dark" alt="オフになっている「機内モード」というラベルのスイッチ、「機内モードはオフです」という行、およびオンになっている「Wi-Fi」というラベルの2つ目のスイッチ" width="243" height="173">
<img src="/assets/fluidui/reference/switch-light.webp?theme=light" alt="オフになっている「機内モード」というラベルのスイッチ、「機内モードはオフです」という行、およびオンになっている「Wi-Fi」というラベルの2つ目のスイッチ" width="243" height="173">
</figure>

## 例

これは、上の図を描画したコードです。`Element`を返します。これは、ウィンドウのツリーが受け取れる任意の場所に配置できます。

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

SwitchPropsは、設定用のオン／オフスイッチであるSwitchのプロパティです。CheckboxPropsであるため、Checked、Disabled、Invalid、OnChangeの意味は同じです。スイッチはIndeterminateを無視します。

ターミナルでこのAPIを読むには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSwitch`を実行します。
