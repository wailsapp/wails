---
title: "Bilah jalur"
description: "Bilah jalur adalah jejak untuk menunjukkan jalur berkas atau lokasi mendalam lainnya, seperti yang terdapat pada pengelola berkas. Bilah ini menjaga bagian akhirnya tetap terlihat ketika jalur lebih panjang daripada ruang yang tersedia, dan setiap langkah dapat dipilih."
slug: "experimental/fluidui/reference/components/path-bar"
sourcePath: "experimental/fluidui/reference/components/path-bar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/path-bar-dark.webp?theme=dark" alt="Jejak lima langkah—Home, Projects, website, assets, dan images—yang dipisahkan oleh tanda chevron, dengan langkah terakhir disorot, di atas baris yang meminta pengguna mengeklik folder" width="505" height="122">
<img src="/assets/fluidui/reference/path-bar-light.webp?theme=light" alt="Jejak lima langkah—Home, Projects, website, assets, dan images—yang dipisahkan oleh tanda chevron, dengan langkah terakhir disorot, di atas baris yang meminta pengguna mengeklik folder" width="505" height="122">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada pohon jendela yang menerima nilai tersebut.

```go
func pathBarExample() fluidui.Element {
	status := fluidui.NewText("Click a folder", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPathBar(&fluidui.PathBar{
			Items: []fluidui.PathStep{
				{ID: "home", Text: "Home"},
				{ID: "projects", Text: "Projects"},
				{ID: "website", Text: "website"},
				{ID: "assets", Text: "assets"},
				{ID: "images", Text: "images"},
			},
			Active:   "images",
			OnSelect: func(id string) { status.Widget.Text = "Open " + id },
		}),
		status)
}
```

## API

### NewPathBar

```go
func NewPathBar(b *PathBar) Element
```

NewPathBar menyediakan satu titik perhentian Tab. Tombol Panah Kiri/Kanan dan Home/End memindahkan kursor papan ketik; Enter/Spasi mengaktifkannya melalui OnSelect. Setiap langkah juga menyediakan fokus aksesibilitas native dan tindakan aktivasi.

### PathBar

```go
type PathBar struct {
	Items    []PathStep
	Active   string
	OnSelect func(id string)
	// contains filtered or unexported fields
}
```

PathBar adalah status sebuah jejak: aplikasi mengubah Items dan Active secara langsung, lalu menginvalidasi host. Jejak tersebut menjaga bagian akhirnya tetap terlihat ketika panjangnya melebihi lebarnya. Fokus papan ketik menampilkan langkah yang sedang difokuskan.

### PathStep

```go
type PathStep struct{ ID, Text string }
```

PathStep adalah satu langkah dalam jejak breadcrumb. ID mengidentifikasi langkah logis dan harus unik di dalam jejak tersebut.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPathBar` dengan salah satu nama di atas.
