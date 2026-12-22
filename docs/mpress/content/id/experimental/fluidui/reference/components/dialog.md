---
title: "Dialog"
description: "Dialog adalah jendela di atas aplikasi yang mempertahankan fokus hingga ditutup. Sebuah tombol membukanya dengan menetapkannya sebagai Trigger, sedangkan tombol Escape, tombol tutup, atau tombol yang menetapkannya sebagai CloseTarget akan menutupnya. Menekan area di luarnya juga akan menutupnya, kecuali StayOpen ditetapkan."
slug: "experimental/fluidui/reference/components/dialog"
sourcePath: "experimental/fluidui/reference/components/dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/dialog-dark.webp?theme=dark" alt="Dialog terbuka berjudul Edit profile, dengan deskripsi, input teks, dan tombol Done, di atas jendela yang diredupkan dengan tombol Open dialog yang membukanya" width="840" height="319">
<img src="/assets/fluidui/reference/dialog-light.webp?theme=light" alt="Dialog terbuka berjudul Edit profile, dengan deskripsi, input teks, dan tombol Done, di atas jendela yang diredupkan dengan tombol Open dialog yang membukanya" width="840" height="319">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func dialogExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open dialog", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dialog"}).ID("open"),
		fluidui.NewDialog(fluidui.DialogProps{
			Title:       "Edit profile",
			Description: "Make changes to your profile, then choose Done.",
			Options:     fluidui.DialogOptions{ContentID: "dialog-body"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(280)},
				fluidui.NewInput(fluidui.InputProps{Placeholder: "Your name"}).ID("name"),
				fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "dialog"})).ID("dialog-body")).ID("dialog"))
}
```

## API

### NewDialog

```go
func NewDialog(props DialogProps, children ...Element) Element
```

NewDialog dipusatkan pada viewport. Anak-anak biasa membentuk tumpukan konten vertikal dengan jarak 16px. ContentID memilih kontainer konten kustom; FooterID mempertahankan footer bernama di luar tumpukan tersebut, dan jika tidak ada FooterID, anak terakhir yang berupa baris tombol akan menjadi footer. ManualPosition menggunakan children dan Bounds sebagaimana diberikan.

Tinggi dialog mengikuti tinggi judul, konten, dan footer, hingga setinggi jendela dikurangi margin 16px. Jika melebihi batas tersebut, konten dapat digulir di dalam area gulir ID::scroll yang menjadi Options.ContentID, sementara judul dan footer tetap pada tempatnya. Jika Height ditetapkan pada dialog, nilai tersebut digunakan sebagai tinggi dialog.

### DialogProps

```go
type DialogProps struct {
	Title, Description string
	Options            DialogOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### DialogOptions

```go
type DialogOptions struct {
	ContentID      string
	FooterID       string
	ManualPosition bool
	// StayOpen ignores presses outside the dialog. Escape still closes it.
	StayOpen bool
}
```

DialogOptions menggunakan penempatan terpusat relatif terhadap viewport seperti pada shadcn. Lebar default dibatasi hingga 512px mulai dari breakpoint 640px, dan di bawah breakpoint tersebut menyisakan margin samping 16px. Height mencakup header, anak-anak, dan anak flex FooterID opsional. ContentID secara opsional menamai anak langsung berupa flex atau area gulir; anak tersebut mengisi ruang antara header dan footer dengan padding samping 24px dan jarak 16px. Area gulir yang tidak memiliki Height sendiri menggunakan tinggi konten yang ditampungnya, dan dialog membesar bersamanya hingga setinggi jendela dikurangi margin 16px; jika melewati batas tersebut, area gulir dapat digulir sementara header dan footer tetap pada tempatnya. Height, MinHeight, MaxHeight, atau tinggi Bounds pada dialog menetapkan tingginya sebagai gantinya. Saat dialog terbuka, perubahan tinggi kontennya menganimasikan dialog secara halus ke ukuran baru dengan mempertahankan pusatnya. Koordinat anak dimulai dari sisi dalam batas, seperti pada sheet dan dialog peringatan. ManualPosition mempertahankan Bounds dan koordinat relatif terhadap leluhur sebagaimana diberikan.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay menampilkan dialog atau popover, memancarkan OpenChange, dan memfokuskan anak aktif pertama. Penutupan mengembalikan fokus sebelumnya. Dialog membatasi fokus keyboard agar tetap berada di dalamnya.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDialog` dengan salah satu nama di atas.
