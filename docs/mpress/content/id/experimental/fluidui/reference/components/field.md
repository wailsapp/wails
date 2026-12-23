---
title: "Bidang"
description: "Bidang mengelompokkan kontrol beserta label, deskripsi, dan pesan validasinya, serta menandai kontrol yang wajib diisi secara eksplisit."
slug: "experimental/fluidui/reference/components/field"
sourcePath: "experimental/fluidui/reference/components/field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/field-dark.webp?theme=dark" alt="Tiga bidang: Email dengan tanda bintang wajib, kotak input, dan deskripsi di bawahnya; Nama pengguna dengan kotak input berbingkai merah dan pesan merah di bawahnya; serta Notifikasi dengan sakelar di samping labelnya" width="532" height="411">
<img src="/assets/fluidui/reference/field-light.webp?theme=light" alt="Tiga bidang: Email dengan tanda bintang wajib, kotak input, dan deskripsi di bawahnya; Nama pengguna dengan kotak input berbingkai merah dan pesan merah di bawahnya; serta Notifikasi dengan sakelar di samping labelnya" width="532" height="411">
</figure>

## Contoh

Berikut adalah kode yang menggambar ilustrasi di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun struktur jendela menerima nilai tersebut.

```go
func fieldExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(340)},
		fluidui.NewField(fluidui.FieldProps{
			Label:       "Email",
			Description: "We never share it.",
			Required:    true,
		}, fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email")),
		// Error shows the message and marks the control invalid.
		fluidui.NewField(fluidui.FieldProps{Label: "Username", Error: "Use at least three characters."},
			fluidui.NewInput(fluidui.InputProps{Value: "ab"})),
		fluidui.NewField(fluidui.FieldProps{Label: "Notifications", Horizontal: true},
			fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify")))
}
```

## API

### NewField

```go
func NewField(props FieldProps, control Element) Element
```

NewField memberi label pada kontrol serta menempatkan deskripsi dan pesan validasinya di bawah kontrol tersebut, dengan keterhubungan yang dapat dikenali teknologi asistif. Menekan label akan memfokuskan kontrol. Error yang tidak kosong menandai kontrol sebagai tidak valid dan menampilkan pesan; Required menambahkan tanda bintang pada label dan menyediakan ruang untuk pesan agar tata letak tidak bergeser saat pesan muncul. Horizontal menempatkan label di samping kontrol.

### FieldProps

```go
type FieldProps struct {
	Label, Description, Error string
	Required, Horizontal      bool
}
```

FieldProps menghubungkan label yang terlihat, deskripsi, dan pesan validasi ke suatu kontrol. Status wajib ditampilkan secara eksplisit, bukan hanya melalui warna.

### NewFieldError

```go
func NewFieldError(message string) Element
```

NewFieldError membuat pesan validasi dengan warna destruktif tema, yang disembunyikan saat kosong.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewField` dengan salah satu nama di atas.
