---
title: "Pemilih warna"
description: "Pemilih warna memilih warna dari kotak saturasi dan kecerahan serta penggeser rona, dengan kolom heksadesimal dan alfa opsional. NewColorPicker mengembalikan pengontrol yang dapat Anda ubah menjadi elemen."
slug: "experimental/fluidui/reference/components/color-picker"
sourcePath: "experimental/fluidui/reference/components/color-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/color-picker-dark.webp?theme=dark" alt="Pemilih warna dengan kotak saturasi ungu, penggeser rona, dan kolom heksadesimal yang menampilkan 7C3AED, di atas baris Aksen #7C3AED" width="403" height="408">
<img src="/assets/fluidui/reference/color-picker-light.webp?theme=light" alt="Pemilih warna dengan kotak saturasi ungu, penggeser rona, dan kolom heksadesimal yang menampilkan 7C3AED, di atas baris Aksen #7C3AED" width="403" height="408">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun dalam pohon jendela yang menerima objek tersebut.

```go
func colorPickerExample() fluidui.Element {
	status := fluidui.NewText("Accent #7C3AED", fluidui.TextProps{})
	picker := fluidui.NewColorPicker(fluidui.ColorPickerOptions{
		Color: color.NRGBA{R: 0x7c, G: 0x3a, B: 0xed, A: 0xff},
		OnCommit: func(c color.NRGBA) {
			status.Widget.Text = fmt.Sprintf("Accent #%02X%02X%02X", c.R, c.G, c.B)
		},
	})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		picker.Element("accent"),
		status)
}
```

## API

### NewColorPicker

```go
func NewColorPicker(options ColorPickerOptions) *ColorPicker
```

NewColorPicker adalah pemilih rona, saturasi, dan nilai dengan kolom heksadesimal, yang dimulai dari options.Color. Tempatkan dalam pohon menggunakan Element, atau menggunakan Widgets untuk AddTree, lalu baca atau atur warnanya menggunakan Color dan SetColor.

### ColorPickerOptions

```go
type ColorPickerOptions struct {
	Color              color.NRGBA
	Alpha, Compact     bool
	OnChange, OnCommit func(color.NRGBA)
}
```

ColorPickerOptions mengonfigurasi pemilih HSV yang dirender oleh GPU. Alpha mengaktifkan gradien opasitas dan nilai heksadesimal delapan digit. Compact menampilkan sampel warna/kolom heksadesimal yang membuka pemilih dalam popover. OnChange melaporkan pengeditan secara langsung; OnCommit melaporkan gestur penunjuk yang selesai, langkah papan ketik, atau pengeditan heksadesimal yang valid. Pembatalan penunjuk mengembalikan warna awal gestur tanpa menerapkannya.

### ColorPicker

```go
type ColorPicker struct {
	// contains filtered or unexported fields
}
```

ColorPicker adalah state yang independen dari perender untuk satu pemilih yang dipasang. Widgets mengikatnya ke satu pohon UI. Semua metode dan callback menggunakan goroutine UI tersebut.

#### Metode

```go
func (p *ColorPicker) BindValue(r Ref[string]) (unbind func(), err error)
```

BindValue menghubungkan pemilih dengan r sebagai warna heksadesimal secara dua arah, seperti yang dilakukan Element.BindValue untuk sebuah kontrol. Pemilih bukan Element: pemilih mengakses pohon melalui Widgets, jadi panggil metode ini setelah Widgets didaftarkan, pada thread UI. Nilai kosong mempertahankan warna yang ada.

```go
func (p *ColorPicker) Color() color.NRGBA
```

```go
func (p *ColorPicker) Element(id string) Element
```

Element merepresentasikan pemilih sebagai elemen yang dapat ditempatkan dalam pohon seperti elemen lainnya, dengan id sebagai ID-nya; pemilih mengikatkan diri ke UI tempat pohon ditambahkan. Seperti Widgets, Element hanya untuk satu pohon yang dipasang pada satu waktu.

```go
func (p *ColorPicker) Open()
```

Open menampilkan popover milik pemilih Compact di bawah sampel warnanya (atau menutupnya).

```go
func (p *ColorPicker) SetColor(value color.NRGBA)
```

SetColor memperbarui pemilih tanpa memanggil callback. Warna akromatik mempertahankan rona terakhir, sehingga menyeret melalui putih atau hitam tidak meresetnya.

```go
func (p *ColorPicker) Widgets(app *UI, id, parent string) []*Widget
```

Widgets mengembalikan definisi dengan urutan induk-sebelum-anak untuk AddTree atau Replace. Widget pertama adalah kontainer flex yang posisi/lebarnya dapat diubah oleh pemanggil. Ikat setiap instance ColorPicker hanya ke satu pohon yang dipasang pada satu waktu.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewColorPicker` dengan salah satu nama di atas.
