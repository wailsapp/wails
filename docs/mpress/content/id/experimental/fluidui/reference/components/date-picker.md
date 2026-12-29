---
title: "Pemilih tanggal"
description: "Pemilih tanggal adalah tombol yang membuka kalender dalam jendela pop-up dan menampilkan tanggal yang dipilih pada tombol tersebut."
slug: "experimental/fluidui/reference/components/date-picker"
sourcePath: "experimental/fluidui/reference/components/date-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/date-picker-dark.webp?theme=dark" alt="Tombol bertuliskan Pilih tanggal jatuh tempo dengan pop-up kalender terbuka di bawahnya, menampilkan Oktober 2026, di atas baris Belum ada tanggal yang dipilih" width="420" height="515">
<img src="/assets/fluidui/reference/date-picker-light.webp?theme=light" alt="Tombol bertuliskan Pilih tanggal jatuh tempo dengan pop-up kalender terbuka di bawahnya, menampilkan Oktober 2026, di atas baris Belum ada tanggal yang dipilih" width="420" height="515">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func datePickerExample() fluidui.Element {
	status := fluidui.NewText("No date chosen", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewDatePicker(fluidui.DatePickerProps{
			Placeholder: "Pick a due date",
			Options: fluidui.DatePickerOptions{Calendar: fluidui.CalendarOptions{
				Month: time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC),
			}},
			OnChange: func(chosen fluidui.CalendarSelection) {
				if len(chosen.Dates) > 0 {
					status.Widget.Text = "Due " + chosen.Dates[0].Format("2 January 2006")
				}
			},
		}).ID("due"),
		status)
}
```

## API

### NewDatePicker

```go
func NewDatePicker(props DatePickerProps) Element
```

### DatePickerProps

```go
type DatePickerProps struct {
	Options           DatePickerOptions
	Placeholder       string
	Disabled, Invalid bool
	OnChange          func(CalendarSelection)
	OnOpenChange      func(bool)
}
```

### DatePickerOptions

```go
type DatePickerOptions struct {
	Calendar CalendarOptions
	Format   func(CalendarSelection) string
	KeepOpen bool
	// contains filtered or unexported fields
}
```

DatePickerOptions menyusun pemicu bergaris luar, popover tertambat, dan Calendar. Calendar memiliki semantik tanggal sipil yang sama dengan CalendarOptions. Pemilihan satu tanggal menutup pop-up, kecuali KeepOpen bernilai true. Mode rentang dan jamak tetap terbuka agar pengguna dapat menyesuaikan pilihan; tombol Escape atau klik di luar akan menutupnya. Format menerima salinan pilihan. Nilai kosong menggunakan Widget.Placeholder (secara default "Pilih tanggal"), terlepas dari Format.

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection adalah nilai dari peristiwa Change kalender. Dates merupakan salinan pilihan yang telah diurutkan. Dalam mode rentang, From dan To juga menyediakan titik akhir; To bernilai nol saat pengguna sedang memilih akhir rentang.

### UI.OpenDatePicker

```go
func (ui *UI) OpenDatePicker(id string) error
```

OpenDatePicker menambatkan dan membuka pop-up, lalu memfokuskan kalendernya. Bulan dari tanggal yang dipilih ditampilkan setiap kali pop-up dibuka (atau bulan yang dikonfigurasi jika nilainya kosong).

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDatePicker` dengan salah satu nama di atas.
