---
title: "Kenop Putar"
description: "Kenop putar memilih angka dalam suatu rentang dengan menyeretnya atau menggunakan tombol panah, untuk kontrol ringkas seperti ukuran kuas."
slug: "experimental/fluidui/reference/components/dial"
sourcePath: "experimental/fluidui/reference/components/dial.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/dial-dark.webp?theme=dark" alt="Kenop putar bundar yang diatur ke nilai tengah, di sebelah teks Ukuran kuas: 50" width="268" height="114">
<img src="/assets/fluidui/reference/dial-light.webp?theme=light" alt="Kenop putar bundar yang diatur ke nilai tengah, di sebelah teks Ukuran kuas: 50" width="268" height="114">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun struktur pohon jendela menerima objek tersebut.

```go
func dialExample() fluidui.Element {
	size := fluidui.NewText("Brush size: 50", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter},
		fluidui.NewDial(fluidui.SliderProps{
			Value: 50,
			Max:   100,
			OnChange: func(v float64) {
				size.Widget.Text = fmt.Sprintf("Brush size: %.0f", v)
			},
		}),
		size)
}
```

## API

### NewDial

```go
func NewDial(p SliderProps) Element
```

NewDial adalah slider yang digambar sebagai kenop putar bundar: seret melintasinya, atau gunakan tombol panah, Home, dan End milik slider. Nilai, rentang, langkah, dan callback-nya sama dengan milik Slider.

### SliderProps

```go
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}
```

SliderProps menggunakan rentang 0..100 jika kedua batas bernilai nol. Nilai default Step adalah 1.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDial` dengan salah satu nama di atas.
