---
title: "Pemilih waktu"
description: "Pemilih waktu mengedit waktu dalam sehari per bidang menggunakan tombol panah atau dengan mengetik. Presisinya dapat berupa jam, menit, atau detik."
slug: "experimental/fluidui/reference/components/time-picker"
sourcePath: "experimental/fluidui/reference/components/time-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/time-picker-dark.webp?theme=dark" alt="Bidang waktu yang menampilkan 07:30 dengan segmen jam dan menitnya, di atas baris Alarm pada 07:30" width="302" height="137">
<img src="/assets/fluidui/reference/time-picker-light.webp?theme=light" alt="Bidang waktu yang menampilkan 07:30 dengan segmen jam dan menitnya, di atas baris Alarm pada 07:30" width="302" height="137">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func timePickerExample() fluidui.Element {
	status := fluidui.NewText("Alarm at 07:30", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewTimePicker(fluidui.TimePickerProps{
			Options: fluidui.TimePickerOptions{Value: fluidui.TimeOfDay{Hour: 7, Minute: 30}},
			OnChange: func(t fluidui.TimeOfDay) {
				status.Widget.Text = fmt.Sprintf("Alarm at %02d:%02d", t.Hour, t.Minute)
			},
		}),
		status)
}
```

## API

### NewTimePicker

```go
func NewTimePicker(props TimePickerProps) Element
```

### TimePickerProps

```go
type TimePickerProps struct {
	Options           TimePickerOptions
	Disabled, Invalid bool
	OnChange          func(TimeOfDay)
	OnCommit          func(TimeOfDay)
}
```

TimePickerProps menyusun bidang waktu dalam sehari native. Options memuat nilai terkontrol, presisi, siklus jam, dan pemformatan lokal opsional. OnChange dipicu untuk nilai yang dikomit, termasuk saat kehilangan fokus, menekan Enter, menekan Panah Atas/Bawah, menggulir roda, dan menggunakan kontrol langkah. OnCommit juga melaporkan penekanan Enter secara eksplisit dan penyelesaian langkah.

### TimePickerOptions

```go
type TimePickerOptions struct {
	// HourCycleExplicit preserves a 24-hour clock when a UI locale is installed.
	HourCycleExplicit bool

	Value     TimeOfDay
	Precision TimePrecision
	Hour12    bool
	Format    func(TimeOfDay) string
	Parse     func(string) (TimeOfDay, error)

}
```

TimePickerOptions mengonfigurasi bidang waktu dalam sehari native. Value dikontrol oleh aplikasi dan hanya berubah ketika pengguna mengomit entri yang valid atau menekan kontrol langkah. Precision secara default adalah menit. Hour12 menampilkan dan menerima format jam 12 jam dengan AM/PM, tetapi tetap mengizinkan entri format 24 jam jika penanda meridiem tidak ada.

Format dan Parse menyediakan tampilan dan metode entri khusus lokal atau platform. Jika Parse bernilai nil, parser default menerima "15", "15:04", "15:04:05", "3 PM", "3:04 PM", dan "3:04:05 PM", dengan spasi kosong di sekeliling yang bersifat opsional serta sufiks meridiem yang tidak peka huruf besar-kecil. Parser kustom boleh mengembalikan TimeOfDay bernilai nol; rentang yang tidak valid ditolak sebelum nilai tersebut digunakan.

Bidang ini mendukung pengeditan teks biasa (pengetikan, pemilihan, papan klip, dan urungkan); Enter mengomit perubahan, Escape mengembalikannya, dan Panah Atas/Bawah mengubah nilai sesuai presisi yang dikonfigurasi. Draf yang tidak valid tetap terlihat dengan Widget.Invalid diaktifkan dan tidak pernah menggantikan Value.

### TimeOfDay

```go
type TimeOfDay struct {
	Hour, Minute, Second int
}
```

TimeOfDay adalah waktu jam dinding tanpa tanggal atau lokasi. Setiap bidang divalidasi secara terpisah: Hour adalah 0..23, sedangkan Minute dan Second adalah 0..59.

### TimePrecision

```go
type TimePrecision string
```

TimePrecision memilih unit terkecil yang diedit dan ditampilkan oleh pemilih waktu. Unit yang lebih kecil dinormalisasi menjadi nol, sehingga nilai dengan presisi jam selalu memiliki menit dan detik bernilai nol.

```go
const (
	TimePrecisionHour   TimePrecision = "hour"
	TimePrecisionMinute TimePrecision = "minute"
	TimePrecisionSecond TimePrecision = "second"
)
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTimePicker` dengan salah satu nama di atas.
