---
title: "Arah"
description: "Kontainer arah menetapkan arah baca untuk semua yang ada di dalamnya. Arah kanan-ke-kiri mencerminkan baris, padding, perataan, dan teks, sehingga antarmuka dalam bahasa Arab atau Ibrani mengalir dari kanan."
slug: "experimental/fluidui/reference/components/direction"
sourcePath: "experimental/fluidui/reference/components/direction.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/direction-dark.webp?theme=dark" alt="Formulir kanan-ke-kiri: label bahasa Arab untuk nama pengguna di sebelah kanan, kolom teks dengan teks placeholder bahasa Arab, serta dua tombol, Simpan dan Batal dalam bahasa Arab, yang dimulai dari tepi kanan" width="807" height="200">
<img src="/assets/fluidui/reference/direction-light.webp?theme=light" alt="Formulir kanan-ke-kiri: label bahasa Arab untuk nama pengguna di sebelah kanan, kolom teks dengan teks placeholder bahasa Arab, serta dua tombol, Simpan dan Batal dalam bahasa Arab, yang dimulai dari tepi kanan" width="807" height="200">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun dalam hierarki jendela yang menerima nilai tersebut.

```go
func directionExample() fluidui.Element {
	return fluidui.NewDirection(fluidui.RightToLeft,
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(8)},
			fluidui.NewText("اسم المستخدم", fluidui.TextProps{}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "اكتب اسمك"}),
			// A row runs from the right, and "start" is the right edge.
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("حفظ", fluidui.ButtonProps{}),
				fluidui.NewButton("إلغاء", fluidui.ButtonProps{Variant: fluidui.Outline}))))
}
```

## API

### NewDirection

```go
func NewDirection(direction Direction, children ...Element) Element
```

NewDirection menetapkan alur visual dan perataan logis yang diwariskan. Widget dan gaya milik pemanggil tetap dipertahankan; gaya efektif diturunkan selama tata letak. Kontainer arah bertingkat menggantikan arah induknya.

### Direction

```go
type Direction string
```

Direction menyediakan alur visual yang diwariskan kepada komponen yang mendukungnya. Nilai kosong akan mewarisi arah; elemen akar tanpa penggantian menggunakan LeftToRight. Direction juga menetapkan arah teks serta mencerminkan inset flex logis, padding, margin, alur baris, dan perataan. Kontainer arah bertingkat menggantikan arah leluhurnya.

```go
const (
	LeftToRight Direction = "ltr"
	RightToLeft Direction = "rtl"
)
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDirection` dengan salah satu nama di atas.
