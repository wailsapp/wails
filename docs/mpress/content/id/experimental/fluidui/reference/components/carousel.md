---
title: "Karusel"
description: "Karusel adalah deretan slide yang bergulir ke samping dengan cara diseret, menggunakan tombol panah, atau menggunakan tombol navigasinya. Karusel dapat berulang, berjalan secara vertikal, atau menampilkan beberapa slide sekaligus."
slug: "experimental/fluidui/reference/components/carousel"
sourcePath: "experimental/fluidui/reference/components/carousel.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/carousel-dark.webp?theme=dark" alt="Kartu berjudul Mountains, Foto 1 dari 4, di dalam karusel, dengan tombol panah bulat untuk kembali dan tombol panah bulat untuk maju di kedua sisinya" width="830" height="280">
<img src="/assets/fluidui/reference/carousel-light.webp?theme=light" alt="Kartu berjudul Mountains, Foto 1 dari 4, di dalam karusel, dengan tombol panah bulat untuk kembali dan tombol panah bulat untuk maju di kedua sisinya" width="830" height="280">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada pohon jendela yang menerima nilai tersebut.

```go
func carouselExample() fluidui.Element {
	var slides []fluidui.Element
	for i, title := range []string{"Mountains", "Lakes", "Forests", "Deserts"} {
		slides = append(slides, fluidui.NewCard(fluidui.CardProps{Title: title, Description: fmt.Sprintf("Photo %d of 4", i+1)},
			fluidui.NewText("Drag, use the arrow keys or press a button.", fluidui.TextProps{}).ID(fmt.Sprintf("caption-%d", i))).ID(fmt.Sprintf("slide-%d", i)))
	}
	// The buttons sit 16px outside the slides, so leave room for them.
	return fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.Edges{Left: 48, Right: 48}},
		fluidui.NewCarousel(fluidui.CarouselProps{Options: fluidui.CarouselOptions{Loop: true}}, slides...).
			WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(160)}))
}
```

## API

### NewCarousel

```go
func NewCarousel(props CarouselProps, slides ...Element) Element
```

### CarouselProps

```go
type CarouselProps struct {
	Options  CarouselOptions
	OnChange func(CarouselState)
}
```

### CarouselOptions

```go
type CarouselOptions struct {
	Vertical, Loop, HideControls bool
	ReducedMotion                bool
	Gap                          float64
	Index                        int
	Align                        CarouselAlign
}
```

CarouselOptions mengonfigurasi anak langsung karusel sebagai slide yang dipertahankan. Bounds mendeskripsikan area tampilan slide yang dipotong. Tombol navigasi standar berukuran 32px ditempatkan 16px di luar area tersebut; sisakan 48px pada setiap sisi dalam tata letak di sekelilingnya. Nilai default Gap adalah 16 piksel logis. FlexStyle.Basis pada slide mengontrol ukuran slotnya termasuk celah; auto mengisi area tampilan. Percent(50) memuat dua slide. Index adalah posisi pemosisian pas berbasis nol; bagian ujung yang dibatasi dapat menggabungkan beberapa slide. Slide mempertahankan status widget-nya saat navigasi atau perubahan ukuran memindahkannya. Penyeretan dengan tetikus menggunakan efek pegas yang berhenti berdasarkan kecepatan. Tombol navigasi, tombol papan ketik, dan ScrollCarouselTo dianimasikan, kecuali ReducedMotion ditetapkan secara lokal atau pada UI. Saat gerakan dikurangi, karusel mengikuti pergerakan penunjuk dan langsung berhenti. Putar otomatis tidak tersedia.

### CarouselState

```go
type CarouselState struct {
	Index, Count         int
	CanPrevious, CanNext bool
}
```

CarouselState mendeskripsikan indeks pemosisian pas saat ini, jumlah posisi pemosisian pas, dan ketersediaan navigasi. Count dapat lebih kecil daripada jumlah slide jika beberapa slide dapat dimuat sekaligus. Peristiwa Change pada Carousel membawa nilai ini setelah slide yang dipilih berubah.

### CarouselAlign

```go
type CarouselAlign uint8
```

CarouselAlign mengontrol posisi slide pada titik pemosisian pasnya. Pada kedua ujungnya, karusel yang tidak berulang membatasi konten agar tidak ada ruang kosong di ujung.

```go
const (
	CarouselCenter CarouselAlign = iota
	CarouselStart
	CarouselEnd
)
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCarousel` dengan salah satu nama di atas.
