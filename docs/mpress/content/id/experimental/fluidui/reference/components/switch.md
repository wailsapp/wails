---
title: "Sakelar"
description: "Sakelar adalah pengaturan aktif atau nonaktif yang langsung berlaku, seperti sakelar lampu."
slug: "experimental/fluidui/reference/components/switch"
sourcePath: "experimental/fluidui/reference/components/switch.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/switch-dark.webp?theme=dark" alt="Sakelar berlabel Mode pesawat dalam keadaan nonaktif, baris yang menyatakan Mode pesawat nonaktif, dan sakelar kedua berlabel Wi-Fi dalam keadaan aktif" width="243" height="173">
<img src="/assets/fluidui/reference/switch-light.webp?theme=light" alt="Sakelar berlabel Mode pesawat dalam keadaan nonaktif, baris yang menyatakan Mode pesawat nonaktif, dan sakelar kedua berlabel Wi-Fi dalam keadaan aktif" width="243" height="173">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada hierarki jendela yang menerima nilai tersebut.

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

SwitchProps adalah props untuk Switch, yaitu sakelar aktif/nonaktif bagi suatu pengaturan. Props ini merupakan CheckboxProps, sehingga Checked, Disabled, Invalid, dan OnChange memiliki arti yang sama; sakelar mengabaikan Indeterminate.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSwitch` dengan salah satu nama di atas.
