---
title: "Kotak centang"
description: "Kotak centang adalah pilihan aktif atau nonaktif. Kotak centang juga dapat berada dalam keadaan tak tentu, untuk induk yang hanya sebagian anaknya dipilih."
slug: "experimental/fluidui/reference/components/checkbox"
sourcePath: "experimental/fluidui/reference/components/checkbox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/checkbox-dark.webp?theme=dark" alt="Tiga kotak centang berlabel: Terima syarat dan ketentuan dalam keadaan tidak dicentang, Kirimi saya berita produk dalam keadaan dicentang, dan Pilih semua dengan tanda pisah yang menunjukkan keadaan tak tentu, di atas tombol Lanjutkan yang diredupkan" width="371" height="240">
<img src="/assets/fluidui/reference/checkbox-light.webp?theme=light" alt="Tiga kotak centang berlabel: Terima syarat dan ketentuan dalam keadaan tidak dicentang, Kirimi saya berita produk dalam keadaan dicentang, dan Pilih semua dengan tanda pisah yang menunjukkan keadaan tak tentu, di atas tombol Lanjutkan yang diredupkan" width="371" height="240">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerimanya.

```go
func checkboxExample() fluidui.Element {
	next := fluidui.NewButton("Continue", fluidui.ButtonProps{Disabled: true})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{
				OnChange: func(accepted bool) { next.Widget.Disabled = !accepted },
			}).ID("terms"),
			fluidui.NewLabel("Accept the terms and conditions").For("terms")),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: true}).ID("news"),
			fluidui.NewLabel("Send me product news").For("news")),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{Indeterminate: true}).ID("some"),
			fluidui.NewLabel("Select all (some chosen)").For("some")),
		next)
}
```

## API

### NewCheckbox

```go
func NewCheckbox(props CheckboxProps) Element
```

### CheckboxProps

```go
type CheckboxProps struct {
	Checked, Disabled, Invalid bool
	// Indeterminate displays a mixed selection. Activation checks the checkbox
	// and clears this state. Ignored by switches.
	Indeterminate bool
	OnChange      func(bool)
}
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCheckbox` dengan salah satu nama di atas.
