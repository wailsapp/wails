---
title: "Grid"
description: "Grid menempatkan elemen turunannya dalam baris dan kolom yang sejajar, dengan track berukuran tetap, fraksional, atau mengikuti konten. Elemen turunan dapat dimulai pada sel tertentu dan membentang melintasi beberapa kolom atau baris."
slug: "experimental/fluidui/reference/components/grid"
sourcePath: "experimental/fluidui/reference/components/grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/grid-dark.webp?theme=dark" alt="Tiga kartu berukuran sama dalam satu baris—Pengunjung, Pesanan, dan Pendapatan—masing-masing menampilkan angka besar, serta kartu keempat, Ringkasan, yang berisi satu baris teks dan membentang selebar area di bawahnya" width="828" height="387">
<img src="/assets/fluidui/reference/grid-light.webp?theme=light" alt="Tiga kartu berukuran sama dalam satu baris—Pengunjung, Pesanan, dan Pendapatan—masing-masing menampilkan angka besar, serta kartu keempat, Ringkasan, yang berisi satu baris teks dan membentang selebar area di bawahnya" width="828" height="387">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun tree jendela menerima nilai tersebut.

```go
func gridExample() fluidui.Element {
	card := func(id, title, value string) fluidui.Element {
		return fluidui.NewCard(fluidui.CardProps{Title: title}, fluidui.NewText(value, fluidui.TextProps{Size: 22, Weight: 600}).ID(id+"-value")).ID(id)
	}
	return fluidui.NewGrid(fluidui.GridStyle{
		// Three equal columns.
		Columns: []fluidui.GridTrack{fluidui.FractionTrack(1), fluidui.FractionTrack(1), fluidui.FractionTrack(1)},
	},
		card("visitors", "Visitors", "12,480"),
		card("orders", "Orders", "342"),
		card("revenue", "Revenue", "$9,120"),
		// This card starts in column one and runs to the end of the row.
		fluidui.NewCard(fluidui.CardProps{Title: "Summary"},
			fluidui.NewText("Traffic is up 8% on last week.", fluidui.TextProps{})).
			InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1})).
		WithFlex(fluidui.FlexStyle{Gap: 12})
}
```

## API

### NewGrid

```go
func NewGrid(style GridStyle, children ...Element) Element
```

### GridStyle

```go
type GridStyle struct {
	Columns, Rows       []GridTrack
	AutoColumn, AutoRow GridTrack
	JustifyItems        FlexAlign
	Dense               bool
}
```

GridStyle menentukan track eksplisit dan track yang dibuat oleh penempatan otomatis. Columns yang kosong dimulai dengan satu kolom. Baris yang tidak ditentukan akan berukuran mengikuti kontennya. JustifyItems menyelaraskan elemen turunan secara horizontal; Flex.AlignItems menyelaraskannya secara vertikal. Dense mengisi celah yang muncul sebelumnya; nilai default mempertahankan urutan baca maju.

### GridTrack

```go
type GridTrack struct {
	Kind       GridTrackKind
	Value, Min float64
}
```

GridTrack menjelaskan track berukuran tetap, mengikuti konten, atau fraksional. Min adalah batas bawah dalam piksel logis. Nilai nol membuat ukuran mengikuti konten.

### FixedTrack

```go
func FixedTrack(pixels float64) GridTrack
```

### FractionTrack

```go
func FractionTrack(weight float64) GridTrack
```

### ContentTrack

```go
func ContentTrack() GridTrack
```

### MinTrack

```go
func MinTrack(minimum float64, track GridTrack) GridTrack
```

### GridCell

```go
type GridCell struct {
	Column, Row, ColumnSpan, RowSpan int
	JustifySelf                      FlexAlign
}
```

GridCell menggunakan posisi awal berbasis satu; nol berarti penempatan otomatis. Rentang nol berarti satu track, sedangkan -1 memperpanjangnya hingga akhir sumbu eksplisit.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewGrid` dengan salah satu nama di atas.
