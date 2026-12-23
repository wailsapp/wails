---
title: "Popover"
description: "Popover adalah panel kecil yang terbuka di samping tombol dan memuat sedikit konten interaktif, seperti formulir singkat. Panel ini tidak bersifat modal: mengeklik area lain atau menekan Escape akan menutupnya."
slug: "experimental/fluidui/reference/components/popover"
sourcePath: "experimental/fluidui/reference/components/popover.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/popover-dark.webp?theme=dark" alt="Popover yang terbuka di bawah tombol Dimensions, dengan judul Dimensions, petunjuk berwarna redup, serta dua input untuk lebar dan tinggi" width="473" height="351">
<img src="/assets/fluidui/reference/popover-light.webp?theme=light" alt="Popover yang terbuka di bawah tombol Dimensions, dengan judul Dimensions, petunjuk berwarna redup, serta dua input untuk lebar dan tinggi" width="473" height="351">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada pohon jendela yang menerima nilai tersebut.

```go
func popoverExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Dimensions", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dimensions"}).ID("open"),
		// The popover opens beside its anchor; its children stack under the title.
		fluidui.NewPopover(fluidui.PopoverProps{
			Title:       "Dimensions",
			Description: "Set the size of the layer.",
			Options:     fluidui.PopoverOptions{AnchorID: "open", Align: fluidui.PopoverStart},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Width, 100%"}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Height, auto"})).ID("dimensions"))
}
```

## API

### NewPopover

```go
func NewPopover(props PopoverProps, children ...Element) Element
```

NewPopover adalah panel yang ditambatkan ke Options.AnchorID dan dibuka oleh tombol yang Trigger-nya merujuk panel tersebut. Jika Title atau Description ditentukan, anak-anak biasa ditumpuk di bawahnya dengan jarak 12px; anak-anak yang ditempatkan menggunakan Bounds tetap berada di posisinya, yang diukur dari sudut panel.

### PopoverProps

```go
type PopoverProps struct {
	Title, Description string
	Options            PopoverOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### PopoverOptions

```go
type PopoverOptions struct {
	AnchorID          string
	Side              PopoverSide
	Align             PopoverAlign
	SideOffset        *float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
}
```

PopoverOptions memosisikan popup relatif terhadap tambatan yang sudah ada. Opsi bernilai nol mempertahankan Bounds manual. Nilai default Side/Align adalah bottom/center dan SideOffset nil menggunakan 4 piksel logis; pointer ke nilai nol menghapus jarak tersebut. Start/end mengikuti arah teks tambatan. Nilai default Bounds.W adalah 288 dan tinggi otomatis mencakup anak-anak dengan padding bawah sebesar 17px. Dimensi Flex dapat menggantikan ukuran ini. Nilai default Parent adalah induk tambatan; penempatan tidak terpotong oleh area gulir leluhur.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay menampilkan dialog atau popover, memancarkan OpenChange, dan memindahkan fokus ke anak pertama yang diaktifkan. Saat ditutup, fokus sebelumnya dipulihkan. Dialog menahan fokus keyboard di dalamnya.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay menutup overlay beserta semua overlay/select bertingkat tanpa mengaktifkan kontrol di bawahnya.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPopover` dengan salah satu nama di atas.
