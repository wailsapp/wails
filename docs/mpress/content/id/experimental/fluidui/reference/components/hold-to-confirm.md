---
title: "Tahan untuk mengonfirmasi"
description: "Tombol tahan-untuk-mengonfirmasi melindungi tindakan destruktif: pengguna harus menekan dan menahannya, dengan penunjuk atau tombol Enter atau Spasi, hingga pengisian progres selesai. Melepaskannya lebih awal akan membatalkan tindakan."
slug: "experimental/fluidui/reference/components/hold-to-confirm"
sourcePath: "experimental/fluidui/reference/components/hold-to-confirm.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark" alt="Tombol merah Hapus proyek di atas baris bertuliskan Tekan dan tahan untuk menghapus" width="263" height="137">
<img src="/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light" alt="Tombol merah Hapus proyek di atas baris bertuliskan Tekan dan tahan untuk menghapus" width="263" height="137">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func holdToConfirmExample() fluidui.Element {
	status := fluidui.NewText("Press and hold to delete", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewHoldToConfirm("Delete project", fluidui.HoldToConfirmProps{
			Variant:   fluidui.Destructive,
			Duration:  1500 * time.Millisecond,
			OnConfirm: func() { status.Widget.Text = "Project deleted" },
			OnCancel:  func() { status.Widget.Text = "Released too soon, nothing deleted" },
		}),
		status)
}
```

## API

### NewHoldToConfirm

```go
func NewHoldToConfirm(text string, props HoldToConfirmProps) Element
```

NewHoldToConfirm membuat tombol ringkas dengan perilaku tahan-untuk-mengonfirmasi. Tombol tersebut mempertahankan teks yang terlihat sebagai nama aksesibelnya dan menambahkan petunjuk untuk aktivasi melalui penunjuk, papan ketik, dan teknologi asistif.

Status yang dihasilkan bersifat internal; pasang Element satu kali dan panggil metode pengontrol pada goroutine UI. Gunakan Into untuk mengakses \*HoldToConfirm miliknya.

### HoldToConfirmProps

```go
type HoldToConfirmProps struct {
	Variant     Variant
	Disabled    bool
	Duration    time.Duration
	Description string
	OnConfirm   func()
	OnCancel    func()
}
```

HoldToConfirmProps mengonfigurasi tindakan destruktif atau berdampak besar yang hanya selesai setelah penekanan berkelanjutan.

Nilai default Duration adalah 1.5 detik. Nilai nol atau negatif akan memilih nilai default; durasi positif digunakan persis seperti yang diberikan. OnConfirm dijalankan satu kali untuk setiap penahanan setelah durasi berlalu. OnCancel dijalankan satu kali jika penunjuk dilepaskan atau meninggalkan kontrol, tombol yang sesuai dilepaskan, fokus berpindah, atau kontrol dinonaktifkan, disembunyikan, atau masuk ke status pemuatan sebelum selesai.

Description menggantikan deskripsi aksesibel. Deskripsi yang dihasilkan menjelaskan durasi penahanan dan perilaku pembatalan.

### HoldToConfirm

```go
type HoldToConfirm struct {
	// contains filtered or unexported fields
}
```

HoldToConfirm adalah tindakan yang dipertahankan. Element memasangnya; Progress dan Holding mengekspos status langsung untuk aplikasi dan pengujian. Penekanan melalui penunjuk dan papan ketik menggunakan clock UI.AnimationTime yang sama, sehingga keduanya selesai tepat pada durasi yang dikonfigurasi.

Penunjuk: tekan dan tahan di dalam kontrol; keluar dari batasnya atau melepaskan lebih awal akan membatalkan tindakan. Papan ketik: fokuskan kontrol lalu tahan Enter atau Spasi; melepaskan tombol yang sesuai akan membatalkan tindakan. Hilangnya fokus, penonaktifan, dan leluhur yang disembunyikan juga membatalkan tindakan.

Saat tombol ditahan, umpan balik visual mengisi tombol dari kiri ke kanan dan menampilkan persentase waktu yang telah berlalu. Dengan UI.ReducedMotion, pengisian berpindah per seperdelapan alih-alih bergerak secara kontinu, tetapi durasi penahanan dan ambang penyelesaian tidak berubah. Status singkat "Dibatalkan" muncul setelah setiap penahanan yang dibatalkan. Aktivasi asistif memulai pewaktu penahanan yang sama, bukan melewatinya.

#### Metode

```go
func (h *HoldToConfirm) Holding() bool
```

Holding melaporkan apakah penahanan melalui penunjuk atau papan ketik sedang aktif.

```go
func (h *HoldToConfirm) Progress() float64
```

Progress mengembalikan fraksi penahanan saat ini dalam rentang \[0, 1]. Nilainya mencapai satu saat tindakan dikonfirmasi dan kembali ke nol setelah pelepasan atau pembatalan.

```go
func (h *HoldToConfirm) Root() *Widget
```

Root mengembalikan widget tombol yang dipertahankan.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoldToConfirm` dengan salah satu nama di atas.
