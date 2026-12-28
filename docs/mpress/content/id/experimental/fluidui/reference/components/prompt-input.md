---
title: "Input prompt"
description: "Input prompt adalah komposer untuk percakapan dengan agen. Ukurannya bertambah saat pengguna mengetik, dapat memuat footer untuk petunjuk atau pemilih model, dan ketika agen bekerja, tombol Kirim berubah menjadi Hentikan."
slug: "experimental/fluidui/reference/components/prompt-input"
sourcePath: "experimental/fluidui/reference/components/prompt-input.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/prompt-input-dark.webp?theme=dark" alt="Kotak prompt multibaris dengan placeholder Minta asisten mengubah sesuatu, petunjuk di bagian bawah, tombol Kirim, dan baris status di bawahnya" width="828" height="237">
<img src="/assets/fluidui/reference/prompt-input-light.webp?theme=light" alt="Kotak prompt multibaris dengan placeholder Minta asisten mengubah sesuatu, petunjuk di bagian bawah, tombol Kirim, dan baris status di bawahnya" width="828" height="237">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun tree milik window menerima nilai tersebut.

```go
func promptInputExample() fluidui.Element {
	status := fluidui.NewText("Ask for a change", fluidui.TextProps{})
	var prompt *fluidui.PromptInput
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPromptInput(fluidui.PromptInputProps{
			Placeholder: "Ask the assistant to change something",
			Footer:      []fluidui.Element{fluidui.NewText("Enter to send, Shift+Enter for a new line", fluidui.TextProps{Size: 12, Truncate: true}).Muted()},
			OnSubmit: func(text string) {
				status.Widget.Text = "Working on: " + text
				// While busy the Send button becomes Stop.
				prompt.SetBusy(true)
			},
			OnStop: func() {
				status.Widget.Text = "Stopped"
				prompt.SetBusy(false)
			},
		}).Into(&prompt),
		status)
}
```

## API

### NewPromptInput

```go
func NewPromptInput(props PromptInputProps) Element
```

NewPromptInput adalah komposer percakapan: field berbingkai yang bertambah besar mengikuti teksnya, di atas baris elemen Footer dan tombol Kirim, atau Hentikan saat Busy. BindValue mengikat teks field seperti pada Textarea, sedangkan BindEnabled mengaktifkan seluruh komposer. Gunakan Into untuk mengakses \*PromptInput miliknya:

	var prompt *fluidui.PromptInput
	fluidui.NewPromptInput(fluidui.PromptInputProps{
		Placeholder: "Ask Claude to change something…",
		OnSubmit:    func(text string) { prompt.SetBusy(true); go run(text) },
		OnStop:      cancel,
	}).Into(&prompt)

### PromptInputProps

```go
type PromptInputProps struct {
	Placeholder      string
	Value            string
	SubmitLabel      string
	StopLabel        string
	Busy             bool
	Disabled         bool
	MinRows, MaxRows int
	OnSubmit         func(text string)
	OnStop           func()
	OnChange         func(string)
	Footer           []Element
}
```

PromptInputProps mengonfigurasi PromptInput, yaitu komposer percakapan dengan agen. Value adalah draf awal dan Placeholder ditampilkan saat field kosong. SubmitLabel dan StopLabel menentukan nama tombol, yang secara default adalah "Kirim" dan "Hentikan". MinRows dan MaxRows membatasi tinggi field, masing-masing 2 dan 10 baris secara default: field bertambah besar mengikuti teks yang diketik, lalu dapat digulir.

Enter mengirimkan teks dan Shift+Enter memulai baris baru. Pengiriman memerlukan teks selain spasi putih, komposer yang tidak Busy atau dinonaktifkan, serta tidak adanya komposisi metode input yang sedang berlangsung. Karena itu, Enter yang mengonfirmasi komposisi hanya akan mengonfirmasinya. Saat dikirim, field dikosongkan dan OnSubmit menerima teks tanpa spasi putih di sekelilingnya. Saat Busy, tombol Kirim digantikan oleh Hentikan, yang memanggil OnStop; draf tetap dapat diedit. OnChange dipanggil untuk setiap perubahan teks, termasuk saat field dikosongkan setelah pengiriman. Footer adalah baris elemen di sebelah kiri tombol, untuk petunjuk atau pemilih model.

### UI.AddPromptInput

```go
func (ui *UI) AddPromptInput(id string, props PromptInputProps) (*PromptInput, error)
```

AddPromptInput adalah NewPromptInput yang diikuti oleh AddTree.

### PromptInput

```go
type PromptInput struct {
	// contains filtered or unexported fields
}
```

PromptInput adalah komposer multibaris dengan tombol Kirim dan Hentikan. Pengeditan menggunakan textarea toolkit, sehingga pemilihan teks, papan klip, urungkan, dan metode input berfungsi seperti pada field teks lainnya.

#### Metode

```go
func (p *PromptInput) Busy() bool
```

Busy melaporkan apakah agen sedang bekerja, sehingga Hentikan ditampilkan sebagai pengganti Kirim.

```go
func (p *PromptInput) Focus() error
```

Focus memindahkan fokus keyboard ke field, dengan caret setelah draf kecuali field tersebut sudah memiliki fokus keyboard.

```go
func (p *PromptInput) Root() *Widget
```

Root mengembalikan bingkai komposer.

```go
func (p *PromptInput) SetBusy(busy bool)
```

SetBusy menampilkan Hentikan sebagai pengganti Kirim saat agen bekerja, lalu mengembalikannya. Jika fokus keyboard berada pada tombol yang digantikan, fokus berpindah ke Hentikan, atau kembali ke field.

```go
func (p *PromptInput) SetValue(value string)
```

SetValue mengganti draf dan menempatkan caret di bagian akhirnya. OnChange dipanggil dan Ref yang terikat diperbarui.

```go
func (p *PromptInput) Submit() bool
```

Submit melakukan hal yang sama seperti Enter: kecuali jika komposer Busy, dinonaktifkan, atau kosong, metode ini mengosongkan field dan memanggil OnSubmit dengan teks yang telah dihapus spasi putih di sekelilingnya. Nilai yang dikembalikan menunjukkan apakah tindakan tersebut dilakukan.

```go
func (p *PromptInput) Value() string
```

Value mengembalikan draf sebagaimana diketik, termasuk spasi putih di sekelilingnya.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPromptInput` dengan salah satu nama di atas.
