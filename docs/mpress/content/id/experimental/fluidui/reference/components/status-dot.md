---
title: "Titik status"
description: "Titik status adalah titik kecil berwarna yang menunjukkan apakah sesuatu sedang berjalan, sehat, gagal, atau luring. Label-nya menamai status tersebut untuk pembaca layar dan ditampilkan sebagai tooltip, karena warna saja tidak cukup."
slug: "experimental/fluidui/reference/components/status-dot"
sourcePath: "experimental/fluidui/reference/components/status-dot.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/status-dot-dark.webp?theme=dark" alt="Empat baris, masing-masing berisi titik berwarna dan label: titik kuning kecokelatan untuk Build sedang berjalan, hijau untuk Pengujian berhasil, merah untuk Deployment gagal, dan abu-abu untuk Agen luring" width="191" height="191">
<img src="/assets/fluidui/reference/status-dot-light.webp?theme=light" alt="Empat baris, masing-masing berisi titik berwarna dan label: titik kuning kecokelatan untuk Build sedang berjalan, hijau untuk Pengujian berhasil, merah untuk Deployment gagal, dan abu-abu untuk Agen luring" width="191" height="191">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada hierarki jendela yang menerima nilai tersebut.

```go
func statusDotExample() fluidui.Element {
	dot := func(id string, props fluidui.StatusDotProps, label string) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewStatusDot(props).ID(id), fluidui.NewText(label, fluidui.TextProps{}).ID(id+"-label")).ID(id + "-row")
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10},
		dot("running", fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}, "Build running"),
		dot("passed", fluidui.StatusDotProps{Tone: fluidui.ToneSuccess, Label: "Passed"}, "Tests passed"),
		dot("failed", fluidui.StatusDotProps{Tone: fluidui.ToneDestructive, Label: "Failed"}, "Deploy failed"),
		dot("offline", fluidui.StatusDotProps{Tone: fluidui.ToneMuted, Label: "Offline"}, "Agent offline"))
}
```

## API

### NewStatusDot

```go
func NewStatusDot(props StatusDotProps) Element
```

NewStatusDot adalah indikator bulat berukuran 8px yang warnanya ditentukan oleh props.Tone. Indikator ini memusatkan dirinya pada baris, di samping teks yang dijelaskannya. Gunakan Into untuk mengakses \*StatusDot miliknya.

	var agent *fluidui.StatusDot
	fluidui.FlexRow(
		fluidui.NewStatusDot(fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}).Into(&agent),
		fluidui.Text("Claude Code"),
	).Gap(8)
	// when it finishes
	agent.SetPulse(false)
	agent.SetTone(fluidui.ToneSuccess)

### StatusDotProps

```go
type StatusDotProps struct {
	Tone Tone
	// Pulse fades the dot in and out, for something in progress. With
	// reduced motion the dot stays solid.
	Pulse bool
	Label string
}
```

StatusDotProps mengonfigurasi StatusDot. Tone menentukan warnanya: ToneWarning dengan Pulse untuk agen yang sedang berjalan, ToneSuccess untuk agen yang menganggur, ToneDestructive untuk kesalahan, dan ToneMuted untuk kondisi luring. ToneNone juga menggunakan warna redup. Label menjelaskan arti titik yang tidak ditampilkan oleh titik itu sendiri: Label menjadi nama aksesibel dan tooltip. Titik tanpa Label adalah dekorasi.

### Tone

```go
type Tone string
```

Tone adalah warna bernama untuk sebuah komponen, terlepas dari Variant-nya: badge Success, peringatan Warning, toggle Purple, atau teks Muted. Setiap tone memiliki nilai terang dan gelap yang dipilih dari tema aktif. Gunakan Element.Color untuk memakai warna Anda sendiri.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive adalah warna destruktif tema, yaitu warna yang digunakan tombol Destructive, pada setiap skin dalam mode terang dan gelap. Warna ini digunakan untuk status kesalahan, seperti StatusDot milik tugas yang gagal. Tones tidak mencantumkannya karena Variant Destructive sudah memberikan tampilan tersebut pada kontrol.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted adalah warna teks tema yang lebih redup pada setiap skin, baik dalam mode terang maupun gelap. Warna ini ditujukan untuk teks dan tipografi, serta tidak menyediakan aksen untuk kontrol.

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

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewStatusDot` dengan salah satu nama di atas.
