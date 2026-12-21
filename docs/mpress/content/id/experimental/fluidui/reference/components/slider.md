---
title: "Penggeser"
description: "Penggeser memilih angka dalam suatu rentang dengan menyeret tombol geser atau menggunakan tombol panah. Nilainya dapat disesuaikan ke kelipatan langkah terdekat."
slug: "experimental/fluidui/reference/components/slider"
sourcePath: "experimental/fluidui/reference/components/slider.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/slider-dark.webp?theme=dark" alt="Dua penggeser horizontal, yang pertama berada pada 40 dari 100 dengan teks Volume: 40 di bawahnya, sedangkan yang kedua berada sedikit sebelum sepertiga pertama lintasannya" width="548" height="176">
<img src="/assets/fluidui/reference/slider-light.webp?theme=light" alt="Dua penggeser horizontal, yang pertama berada pada 40 dari 100 dengan teks Volume: 40 di bawahnya, sedangkan yang kedua berada sedikit sebelum sepertiga pertama lintasannya" width="548" height="176">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada struktur jendela yang menerima nilai tersebut.

```go
func sliderExample() fluidui.Element {
	volume := fluidui.NewText("Volume: 40", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewSlider(fluidui.SliderProps{
			Value: 40,
			Max:   100,
			OnChange: func(v float64) {
				volume.Widget.Text = fmt.Sprintf("Volume: %.0f", v)
			},
		}),
		volume,
		fluidui.NewSlider(fluidui.SliderProps{Min: 0.5, Max: 2, Step: 0.25, Value: 1}))
}
```

## API

### NewSlider

```go
func NewSlider(props SliderProps) Element
```

### SliderProps

```go
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}
```

SliderProps menggunakan rentang 0..100 jika kedua batas bernilai nol. Nilai default Step adalah 1.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSlider` dengan salah satu nama di atas.
