---
title: "Input OTP"
description: "Input OTP mengumpulkan kode pendek, satu karakter pada satu waktu dalam sel terpisah, dengan perpindahan fokus otomatis dan dukungan penempelan. Komponen ini memberi tahu Anda saat kode sudah lengkap."
slug: "experimental/fluidui/reference/components/input-otp"
sourcePath: "experimental/fluidui/reference/components/input-otp.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-otp-dark.webp?theme=dark" alt="Enam sel kode dalam dua kelompok yang masing-masing terdiri dari tiga sel; tiga sel pertama berisi 4, 2, dan 8, di atas baris Masukkan kode enam digit" width="415" height="147">
<img src="/assets/fluidui/reference/input-otp-light.webp?theme=light" alt="Enam sel kode dalam dua kelompok yang masing-masing terdiri dari tiga sel; tiga sel pertama berisi 4, 2, dan 8, di atas baris Masukkan kode enam digit" width="415" height="147">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun dalam hierarki jendela yang menerima nilai tersebut.

```go
func inputOTPExample() fluidui.Element {
	status := fluidui.NewText("Enter the six-digit code", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewInputOTP(fluidui.InputOTPProps{
			Value: "428",
			Options: fluidui.InputOTPOptions{
				Groups:     []int{3, 3},
				Pattern:    fluidui.OTPDigits,
				OnComplete: func(code string) { status.Widget.Text = "Code " + code + " entered" },
			},
		}),
		status)
}
```

## API

### NewInputOTP

```go
func NewInputOTP(props InputOTPProps) Element
```

### InputOTPProps

```go
type InputOTPProps struct {
	Value              string
	Options            InputOTPOptions
	Disabled, Invalid  bool
	OnChange, OnCommit func(string)
}
```

### InputOTPOptions

```go
type InputOTPOptions struct {
	MaxLength        int
	Groups           []int
	HideSeparators   bool
	Pattern          string
	PasteTransformer func(string) string
	OnComplete       func(string)
	// contains filtered or unexported fields
}
```

InputOTPOptions mengonfigurasi satu nilai yang dapat diedit dan ditampilkan dalam slot tetap. MaxLength secara default menyediakan enam slot rune. Groups membagi slot-slot tersebut; nil menggunakan satu kelompok. Kelompok dipisahkan dengan tanda minus, atau hanya dengan jarak 8px jika tanda tersebut disembunyikan. Pattern menggunakan sintaks regexp Go dan menguji seluruh nilai usulan yang tidak kosong; tambahkan jangkar pada ekspresi khusus jika kecocokan seluruh nilai diperlukan. Nilai kosong selalu tetap valid. Pattern yang nil atau kosong mengizinkan karakter apa pun. PasteTransformer dijalankan sebelum validasi pola, misalnya untuk menghapus tanda hubung dari kode verifikasi yang disalin. Metode input, papan klip, dan riwayat menggunakan ID widget OTP secara langsung. Widget.Text adalah nilainya.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputOTP` dengan salah satu nama di atas.
