---
title: "Kotak kombo"
description: "Kotak kombo adalah input teks dengan daftar saran yang menyempit saat pengguna mengetik. Komponen ini cocok untuk daftar panjang dan dapat menghapus pilihannya."
slug: "experimental/fluidui/reference/components/combobox"
sourcePath: "experimental/fluidui/reference/components/combobox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/combobox-dark.webp?theme=dark" alt="Kotak kombo dengan teks tempat penampung Cari framework dan daftar yang terbuka di bawahnya, menampilkan Wails, Gio, Ebitengine, dan Fyne" width="487" height="315">
<img src="/assets/fluidui/reference/combobox-light.webp?theme=light" alt="Kotak kombo dengan teks tempat penampung Cari framework dan daftar yang terbuka di bawahnya, menampilkan Wails, Gio, Ebitengine, dan Fyne" width="487" height="315">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di bagian mana pun dalam pohon jendela yang menerima nilai tersebut.

```go
func comboboxExample() fluidui.Element {
	status := fluidui.NewText("Search a framework", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(300)},
		fluidui.NewCombobox(fluidui.ComboboxProps{
			Placeholder: "Search a framework",
			Options: fluidui.ComboboxOptions{
				ShowClear:     true,
				AutoHighlight: true,
				Options: []fluidui.ComboboxOption{
					{Value: "wails", Text: "Wails"},
					{Value: "gio", Text: "Gio"},
					{Value: "ebiten", Text: "Ebitengine"},
					{Value: "fyne", Text: "Fyne"},
				},
			},
			OnChange: func(choice fluidui.ComboboxSelection) { status.Widget.Text = "Selected: " + choice.Text },
		}).ID("framework"),
		status)
}
```

## API

### NewCombobox

```go
func NewCombobox(props ComboboxProps) Element
```

### ComboboxProps

```go
type ComboboxProps struct {
	Options            ComboboxOptions
	Placeholder        string
	Disabled, Invalid  bool
	OnChange, OnCommit func(ComboboxSelection)
	OnQueryChange      func(string)
	OnOpenChange       func(bool)
}
```

### ComboboxOptions

```go
type ComboboxOptions struct {
	Options                    []ComboboxOption
	Selected, Query, EmptyText string
	ShowClear, AutoHighlight   bool
	DisableLoop                bool
	MaxHeight                  float64
	Filter                     func(ComboboxOption, string) bool
	// contains filtered or unexported fields
}
```

ComboboxOptions mengonfigurasi kotak kombo yang dapat diedit dengan pilihan tunggal. Selected adalah Value yang telah dikomit, sedangkan Query adalah label yang dapat diedit. ID+"::input" yang dihasilkan mendukung pemilihan teks biasa, riwayat pengeditan, dan papan klip. Setelah Add, gunakan metode setter alih-alih menetapkan Selected atau Query secara langsung.

Pemfilteran mempertahankan urutan opsi dan menggunakan pencocokan substring yang tidak peka huruf besar-kecil terhadap label dan Keywords. Filter dapat menyediakan pencocokan yang mempertimbangkan lokal atau kebijakan lain; perilaku bawaan ini tidak mereproduksi aturan lokal Intl.Collator. MaxHeight membatasi tinggi daftar yang dapat digulir (secara bawaan 348 piksel logis). AutoHighlight memilih hasil aktif pertama saat pengguna mengetik; jika tidak, hanya tombol panah dan gerakan penunjuk yang menyorot hasil. Secara bawaan, navigasi berulang dari awal setelah mencapai akhir, dan sebaliknya.

### ComboboxOption

```go
type ComboboxOption struct {
	Value, Text string
	Icons       IconSlots
	Disabled    bool
	Keywords    []string
}
```

ComboboxOption adalah satu pilihan. Value tidak boleh kosong dan harus unik; Text secara bawaan menggunakan Value. Pilihan yang dinonaktifkan tetap terlihat, tetapi tidak dapat dipilih.

### ComboboxSelection

```go
type ComboboxSelection struct{ Value, Text string }
```

ComboboxSelection adalah rekam keadaan yang tidak dapat diubah dari pilihan yang telah dikomit. Setelah pilihan dihapus, kedua bidang kosong; hasil yang disorot bukan merupakan pilihan.

### UI.OpenCombobox

```go
func (ui *UI) OpenCombobox(id string) error
```

OpenCombobox membuka daftar yang ditambatkan sementara fokus papan ketik tetap berada di inputnya.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCombobox` dengan salah satu nama di atas.
