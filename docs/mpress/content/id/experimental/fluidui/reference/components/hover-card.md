---
title: "Kartu saat diarahkan"
description: "Kartu saat diarahkan menampilkan pratinjau tujuan tautan atau nama ketika penunjuk berada di atasnya, lalu menutup ketika penunjuk meninggalkannya. Kartu ini digunakan untuk detail tambahan yang dapat dilewati pengguna."
slug: "experimental/fluidui/reference/components/hover-card"
sourcePath: "experimental/fluidui/reference/components/hover-card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hover-card-dark.webp?theme=dark" alt="Baris bertuliskan Dirilis oleh dan tautan @wails, dengan kartu terbuka di bawah tautan yang berjudul Tim Wails dan berisi deskripsi singkat" width="399" height="230">
<img src="/assets/fluidui/reference/hover-card-light.webp?theme=light" alt="Baris bertuliskan Dirilis oleh dan tautan @wails, dengan kartu terbuka di bawah tautan yang berjudul Tim Wails dan berisi deskripsi singkat" width="399" height="230">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda letakkan di mana pun dalam hierarki jendela yang menerima nilai tersebut.

```go
func hoverCardExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
		fluidui.NewText("Released by", fluidui.TextProps{}),
		fluidui.NewButton("@wails", fluidui.ButtonProps{Variant: fluidui.Link}).ID("author"),
		// The card opens when the pointer rests on the anchor, and closes when it leaves.
		fluidui.NewHoverCard(fluidui.HoverCardProps{
			Title:       "The Wails team",
			Description: "Build desktop apps in Go with a native look. Joined March 2019.",
			Options:     fluidui.HoverCardOptions{AnchorID: "author"},
		}).ID("author-card"))
}
```

## API

### NewHoverCard

```go
func NewHoverCard(props HoverCardProps, children ...Element) Element
```

### HoverCardProps

```go
type HoverCardProps struct {
	Title, Description string
	Options            HoverCardOptions
	OnOpenChange       func(bool)
}
```

### HoverCardOptions

```go
type HoverCardOptions struct {
	AnchorID              string
	Side                  HoverCardSide
	Align                 HoverCardAlign
	SideOffset            *float64
	AlignOffset           float64
	OpenDelay, CloseDelay *time.Duration
	CollisionPadding      float64
	Manual                bool
	// contains filtered or unexported fields
}
```

HoverCardOptions memasang pratinjau nonmodal pada widget yang sudah ada. Nilai nil untuk penundaan menggunakan nilai bawaan Radix, yaitu 700 md untuk membuka dan 300 md untuk menutup; penunjuk ke nilai nol membuat tindakan berlangsung seketika. SideOffset nil bernilai 4 px. Nilai bawaan Side dan Align adalah bawah/tengah. Nilai bawaan Bounds.W adalah 256 px, sedangkan Bounds.H ditentukan dari konten. Nilai bawaan Parent adalah induk jangkar sehingga kepemilikan modal tetap dipertahankan, sementara kartu itu sendiri tidak terpotong oleh leluhurnya. Text/Content membentuk judul/isi yang dapat dipilih. Widget anak arbitrer didukung, tetapi seperti pada Radix HoverCard, widget tersebut dikecualikan dari navigasi Tab berurutan.

Manual digunakan untuk kartu yang diminta pengguna: penunjuk dan fokus pada jangkar tidak melakukan apa pun, dan kartu dibuka serta ditutup melalui OpenHoverCard dan CloseHoverCard. Kartu tetap nonmodal, sehingga penekanan di luarnya dan tombol Escape tetap menutupnya, lalu penekanan tersebut diteruskan ke tempat tujuannya. AlignOffset menggeser kartu sepanjang tepi jangkar.

### UI.OpenHoverCard

```go
func (ui *UI) OpenHoverCard(id string) error
```

OpenHoverCard langsung membuka kartu tanpa memindahkan fokus atau mengganggu gestur penunjuk. Gunakan peristiwa penunjuk/fokus dan StepHoverCards untuk penundaan yang telah dikonfigurasi.

### UI.CloseHoverCard

```go
func (ui *UI) CloseHoverCard(id string) error
```

CloseHoverCard langsung menutup kartu. Penunjuk/fokus yang diam tidak membuka kembali pratinjau yang telah ditutup; meninggalkan lalu memasuki kembali jangkar akan memulai penundaan baru.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoverCard` dengan salah satu nama di atas.
