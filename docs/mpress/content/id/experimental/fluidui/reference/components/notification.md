---
title: "Notifikasi"
description: "Notifikasi adalah kartu pesan dengan judul, deskripsi, dan kontrol untuk menutupnya. Tingkat keparahannya memberinya warna dan simbol tersendiri, sehingga notifikasi tidak hanya mengandalkan warna."
slug: "experimental/fluidui/reference/components/notification"
sourcePath: "experimental/fluidui/reference/components/notification.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/notification-dark.webp?theme=dark" alt="Tiga kartu notifikasi yang ditumpuk: Pembaruan siap sebagai informasi, Pengunggahan selesai sebagai keberhasilan, dan Penyimpanan hampir penuh sebagai peringatan; masing-masing memiliki simbol dan tombol tutup" width="644" height="390">
<img src="/assets/fluidui/reference/notification-light.webp?theme=light" alt="Tiga kartu notifikasi yang ditumpuk: Pembaruan siap sebagai informasi, Pengunggahan selesai sebagai keberhasilan, dan Penyimpanan hampir penuh sebagai peringatan; masing-masing memiliki simbol dan tombol tutup" width="644" height="390">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func notificationExample() fluidui.Element {
	status := fluidui.NewText("Nothing dismissed yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(420)},
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Update ready", Description: "Restart to finish installing version 3.2.",
			Severity:  fluidui.ToneInfo,
			OnDismiss: func() { status.Widget.Text = "Dismissed" }}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Upload finished", Description: "12 photos were added to Holiday.", Severity: fluidui.ToneSuccess}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Storage almost full", Description: "You have used 95% of your space.", Severity: fluidui.ToneWarning}),
		status)
}
```

## API

### NewNotification

```go
func NewNotification(props NotificationProps) Element
```

NewNotification adalah pemberitahuan sebaris tentang hasil suatu proses, dengan simbol yang menunjukkan tingkat keparahannya dan tombol untuk menutupnya. Tidak seperti Alert yang tetap ditampilkan, pemberitahuan ini dapat ditutup. Dismiss menyembunyikannya dari tata letak dan pengujian hit, lalu memanggil OnDismiss satu kali melalui aktivasi tombol biasa.

### NotificationProps

```go
type NotificationProps struct {
	Title, Description string
	Severity           Tone
	OnDismiss          func()
}
```

NotificationProps menentukan isi notifikasi. Severity dapat berupa ToneInfo (nilai nol juga ditampilkan sebagai informasi), ToneSuccess, ToneWarning, atau ToneDestructive untuk kesalahan. Tingkat keparahan ditampilkan dengan warna dan simbol tersendiri, sehingga tidak hanya mengandalkan warna.

### Tone

```go
type Tone string
```

Tone adalah warna bernama untuk komponen, yang tidak bergantung pada Variant-nya: lencana Success, peringatan Warning, tombol alih Purple, atau teks Muted. Setiap tone memiliki nilai terang dan gelap yang dipilih dari tema aktif. Gunakan Element.Color untuk menentukan warna Anda sendiri.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive adalah warna destruktif tema—warna yang dimiliki tombol Destructive—pada setiap skin, baik terang maupun gelap. Warna ini digunakan untuk status kesalahan, misalnya StatusDot milik tugas yang gagal. Tones tidak mencantumkannya karena Variant Destructive sudah memberikan tampilan tersebut pada kontrol.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted adalah warna teks tema yang lebih redup pada setiap skin, baik terang maupun gelap. Warna ini ditujukan untuk teks dan tipografi, serta tidak memiliki aksen untuk diterapkan pada kontrol.

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNotification` dengan salah satu nama di atas.
