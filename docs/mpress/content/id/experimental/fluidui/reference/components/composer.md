---
title: "Penyusun"
description: "Penyusun adalah kotak tempat pengguna mengetik pesan. Enter mengirim pesan, Shift+Enter memulai baris baru, dan kotak ini dapat menampilkan petunjuk, status sibuk, serta status dinonaktifkan. Komponen ini tidak menyimpan riwayat dan tidak memulai transport apa pun."
slug: "experimental/fluidui/reference/components/composer"
sourcePath: "experimental/fluidui/reference/components/composer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/composer-dark.webp?theme=dark" alt="Kotak pesan dengan placeholder Tulis balasan, petunjuk tentang Enter dan Shift+Enter, serta tombol Kirim, dengan baris status di bawahnya" width="828" height="236">
<img src="/assets/fluidui/reference/composer-light.webp?theme=light" alt="Kotak pesan dengan placeholder Tulis balasan, petunjuk tentang Enter dan Shift+Enter, serta tombol Kirim, dengan baris status di bawahnya" width="828" height="236">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun dalam pohon jendela yang menerima nilai tersebut.

```go
func composerExample() fluidui.Element {
	status := fluidui.NewText("Nothing sent yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewComposer(fluidui.ComposerProps{
			Placeholder: "Write a reply",
			Hint:        "Enter to send, Shift+Enter for a new line",
			SubmitLabel: "Send",
			OnSubmit:    func(text string) { status.Widget.Text = fmt.Sprintf("Sent %d characters", len(text)) },
		}),
		status)
}
```

## API

### NewComposer

```go
func NewComposer(props ComposerProps) Element
```

NewComposer membuat penyusun. ID yang dihasilkan adalah "\<id>::input", "\<id>::submit", dan "\<id>::hint". Gunakan Into untuk mengakses \*Composer miliknya.

### ComposerProps

```go
type ComposerProps struct {
	Value, Placeholder string
	Disabled, Busy     bool
	Label, Hint        string
	SubmitLabel        string
	BusyLabel          string
	OnChange, OnSubmit func(string)
	OnKey              func(Key, Modifiers) bool
}
```

ComposerProps mengonfigurasi penyusun pesan multibaris. Value adalah draf awal. Disabled menonaktifkan pengeditan dan pengiriman; Busy membuat draf tetap dapat diedit, tetapi menonaktifkan pengiriman dan menandai tindakan kirim sebagai sibuk.

Enter mengirim pesan, Shift+Enter menyisipkan baris baru, dan OnKey dapat menangani tombol lain sebelum perilaku default tersebut dijalankan. OnSubmit menerima draf yang spasi kosong di awal dan akhirnya telah dihapus, serta tidak dipanggil untuk penyusun yang kosong atau tidak tersedia. Komponen ini tidak mengosongkan draf atau memulai transport apa pun.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewComposer` dengan salah satu nama di atas.
