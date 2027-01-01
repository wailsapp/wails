---
title: "Kerangka"
description: "Kerangka adalah blok abu-abu lembut yang menggantikan sementara konten yang masih dimuat, sehingga halaman tidak bergeser ketika konten muncul."
slug: "experimental/fluidui/reference/components/skeleton"
sourcePath: "experimental/fluidui/reference/components/skeleton.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/skeleton-dark.webp?theme=dark" alt="Lingkaran abu-abu dengan dua bilah abu-abu yang panjangnya berbeda di sampingnya, menyerupai kerangka avatar dengan judul dan subjudul" width="840" height="134">
<img src="/assets/fluidui/reference/skeleton-light.webp?theme=light" alt="Lingkaran abu-abu dengan dua bilah abu-abu yang panjangnya berbeda di sampingnya, menyerupai kerangka avatar dengan judul dan subjudul" width="840" height="134">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada pohon jendela yang menerima nilai tersebut.

```go
func skeletonExample() fluidui.Element {
	// A skeleton holds the place of content that is still loading.
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSkeleton().ID("avatar").WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
			fluidui.NewSkeleton().WithWidth(fluidui.Px(260)).WithHeight(fluidui.Px(16)),
			fluidui.NewSkeleton().WithWidth(fluidui.Px(190)).WithHeight(fluidui.Px(16))))
}
```

## API

### NewSkeleton

```go
func NewSkeleton() Element
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSkeleton` dengan nama apa pun di atas.
