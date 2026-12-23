---
title: "Grup radio"
description: "Grup radio menawarkan beberapa opsi, dan tepat satu opsi dipilih. Tombol panah memindahkan pilihan di antara opsi tersebut, dan masing-masing opsi dapat dinonaktifkan."
slug: "experimental/fluidui/reference/components/radio-group"
sourcePath: "experimental/fluidui/reference/components/radio-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/radio-group-dark.webp?theme=dark" alt="Empat opsi radio, Starter (dipilih), Pro, Team, dan Enterprise yang diredupkan, di atas baris Paket: Starter" width="178" height="262">
<img src="/assets/fluidui/reference/radio-group-light.webp?theme=light" alt="Empat opsi radio, Starter (dipilih), Pro, Team, dan Enterprise yang diredupkan, di atas baris Paket: Starter" width="178" height="262">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun dalam hierarki jendela yang menerima nilai tersebut.

```go
func radioGroupExample() fluidui.Element {
	status := fluidui.NewText("Plan: Starter", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewRadioGroup(fluidui.RadioGroupProps{
			Value: "starter",
			Options: []fluidui.Choice{
				{Value: "starter", Text: "Starter"},
				{Value: "pro", Text: "Pro"},
				{Value: "team", Text: "Team"},
				{Value: "enterprise", Text: "Enterprise", Disabled: true},
			},
			OnChange: func(plan string) { status.Widget.Text = "Plan: " + plan },
		}).ID("plan"),
		status)
}
```

## API

### NewRadioGroup

```go
func NewRadioGroup(props RadioGroupProps) Element
```

NewRadioGroup memberikan kontrol radio dan label yang mudah dibaca untuk setiap opsi. Status grup dan navigasi papan ketik menggunakan model interaksi radio yang sudah ada.

### RadioGroupProps

```go
type RadioGroupProps struct {
	Options  []Choice
	Value    string
	Disabled bool
	OnChange func(string)
}
```

### Choice

```go
type Choice struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the label where the component draws them
	// (toggle groups); other components ignore it.
	Icons IconSlots
}
```

Choice mendeskripsikan satu nilai dalam grup pilihan yang dipertahankan.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRadioGroup` dengan salah satu nama di atas.
