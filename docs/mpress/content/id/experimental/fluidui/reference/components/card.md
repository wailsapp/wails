---
title: "Kartu"
description: "Kartu adalah panel berbingkai yang mengelompokkan konten terkait. Jika memiliki judul, deskripsi, atau tindakan, kartu akan memiliki header di atas garis tipis, sedangkan semua konten lainnya berada di bawahnya."
slug: "experimental/fluidui/reference/components/card"
sourcePath: "experimental/fluidui/reference/components/card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/card-dark.webp?theme=dark" alt="Kartu berjudul Paket tim dengan lencana Populer di sebelah kanannya, deskripsi, harga, baris tentang jumlah pengguna, dan tombol Pilih paket" width="588" height="324">
<img src="/assets/fluidui/reference/card-light.webp?theme=light" alt="Kartu berjudul Paket tim dengan lencana Populer di sebelah kanannya, deskripsi, harga, baris tentang jumlah pengguna, dan tombol Pilih paket" width="588" height="324">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun dalam pohon jendela yang menerima nilai tersebut.

```go
func cardExample() fluidui.Element {
	return fluidui.NewCard(fluidui.CardProps{
		Title: "Team plan", Description: "Everything your team needs to ship.",
		Actions: []fluidui.Element{fluidui.NewBadge("Popular", fluidui.Secondary)}},
		fluidui.NewText("$24 per seat each month", fluidui.TextProps{Weight: 600}),
		fluidui.NewText("Up to 20 seats, 100 GB of shared storage.", fluidui.TextProps{}),
		fluidui.NewButton("Choose plan", fluidui.ButtonProps{})).ID("plan").
		WithWidth(fluidui.Px(380))
}
```

## API

### NewCard

```go
func NewCard(props CardProps, children ...Element) Element
```

NewCard adalah kontainer: elemen turunannya berpartisipasi dalam tata letak dan interaksi.

### CardProps

```go
type CardProps struct {
	Title, Description string
	Actions            []Element
	Layout             *FlexStyle
}
```

CardProps mengontrol tata letak header dan konten kartu.

Jika Title, Description, atau Actions ditentukan, kartu akan memiliki header di atas garis tipis: judul, deskripsi dengan teks berwarna redup di bawahnya, dan tindakan di bagian akhirnya. Jika Layout bernilai nil, konten ditata dalam kolom dengan padding 16px dan jarak 8px; tanpa header, konten ditata dalam kolom dengan padding 24px dan jarak 16px. Tata letak yang diberikan digunakan apa adanya.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCard` dengan salah satu nama di atas.
