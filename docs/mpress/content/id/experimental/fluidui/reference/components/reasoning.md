---
title: "Penalaran"
description: "Baris penalaran menunjukkan apa yang dipikirkan model sebelum menjawab. Baris ini dapat diciutkan, dan saat model masih berpikir, baris menampilkan Berpikir dengan efek kilau."
slug: "experimental/fluidui/reference/components/reasoning"
sourcePath: "experimental/fluidui/reference/components/reasoning.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/reasoning-dark.webp?theme=dark" alt="Dua baris penalaran: baris Pemikiran yang terbuka dengan dua paragraf Markdown, dan baris Berpikir yang masih berjalan" width="796" height="249">
<img src="/assets/fluidui/reference/reasoning-light.webp?theme=light" alt="Dua baris penalaran: baris Pemikiran yang terbuka dengan dua paragraf Markdown, dan baris Berpikir yang masih berjalan" width="796" height="249">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func reasoningExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewReasoning(fluidui.ReasoningProps{
			Open: true,
			Text: "The user wants the **defaults** applied before the file is read.\n\nThe loader zeroes the struct, so the defaults are lost. I'll apply them first, then decode.",
		}),
		// An active row says "Thinking" and shimmers until you set it inactive.
		fluidui.NewReasoning(fluidui.ReasoningProps{Active: true, Text: "Let me check the tests"}))
}
```

## API

### NewReasoning

```go
func NewReasoning(props ReasoningProps) Element
```

NewReasoning adalah baris untuk penalaran model dalam linimasa agen. Saat tertutup, tampilannya berupa satu baris: ikon otak; "Berpikir" dengan efek kilau selama Active, atau "Pemikiran" setelah selesai; lalu awal penalaran sebagai teks biasa berwarna redup yang dipotong agar muat; serta sebuah chevron. Penunjuk, Enter, dan Space akan membukanya untuk menampilkan penalaran sebagai Markdown berwarna redup di bawah label. Penalaran yang panjang dapat digulir jika melampaui batas tinggi, dan selama Active serta terbuka, baris akan mempertahankan teks terbaru agar tetap terlihat, kecuali pembaca telah menggulir ke atas untuk membaca. BindOpen membuka dan menutupnya. Gunakan Into untuk mengakses \*Reasoning miliknya:

	var thought *fluidui.Reasoning
	fluidui.NewReasoning(fluidui.ReasoningProps{Active: true}).Into(&thought)
	// as deltas stream in
	thought.AppendText(delta)
	// when the model stops thinking
	thought.SetActive(false)

### ReasoningProps

```go
type ReasoningProps struct {
	Text         string
	Active, Open bool
	OnOpenChange func(bool)
}
```

ReasoningProps mengonfigurasi baris Reasoning. Text adalah penalaran model dalam Markdown. Active berarti model masih berpikir: baris menampilkan "Berpikir" dengan efek kilau, lalu menampilkan "Pemikiran" saat tidak lagi aktif. Open membuatnya terbuka sejak awal. OnOpenChange dipanggil saat pengguna membuka atau menutupnya.

### Reasoning

```go
type Reasoning struct {
	// contains filtered or unexported fields
}
```

Reasoning adalah pemikiran model dalam linimasa agen: satu baris sederhana yang dapat dibuka untuk menampilkan seluruh isinya.

#### Metode

```go
func (c *Reasoning) Active() bool
```

Active melaporkan apakah model masih berpikir.

```go
func (c *Reasoning) AppendText(delta string)
```

AppendText menambahkan delta ke akhir penalaran saat model mengalirkannya.

```go
func (c *Reasoning) Open() bool
```

Open melaporkan apakah baris menampilkan seluruh penalaran.

```go
func (c *Reasoning) Root() *Widget
```

Root mengembalikan widget baris yang dapat diciutkan.

```go
func (c *Reasoning) SetActive(active bool)
```

SetActive menentukan apakah model masih berpikir: "Berpikir" dengan efek kilau, atau "Pemikiran". Baris yang tidak aktif tidak meminta frame apa pun.

```go
func (c *Reasoning) SetOpen(open bool)
```

SetOpen membuka atau menutup baris seperti yang dilakukan pengguna, sehingga OnOpenChange dipanggil.

```go
func (c *Reasoning) SetText(text string)
```

SetText mengganti penalaran.

```go
func (c *Reasoning) Text() string
```

Text mengembalikan penalaran dalam Markdown.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewReasoning` dengan salah satu nama di atas.
