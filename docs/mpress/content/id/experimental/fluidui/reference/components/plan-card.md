---
title: "Kartu rencana"
description: "Kartu rencana menampilkan rencana yang diajukan agen dalam Markdown sebelum agen mulai bekerja. Menu di bagian kepala memuat tindakan yang dapat dilakukan terhadap rencana, sedangkan tombol di bagian bawah memungkinkan pengguna melanjutkan perencanaan atau menjalankan rencana."
slug: "experimental/fluidui/reference/components/plan-card"
sourcePath: "experimental/fluidui/reference/components/plan-card.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/plan-card-dark.webp?theme=dark" alt="Kartu rencana dengan judul, tiga langkah bernomor, tombol menu di bagian kepala, tombol Lanjutkan perencanaan dan Jalankan rencana, serta baris status di bawahnya" width="828" height="362">
<img src="/assets/fluidui/reference/plan-card-light.webp?theme=light" alt="Kartu rencana dengan judul, tiga langkah bernomor, tombol menu di bagian kepala, tombol Lanjutkan perencanaan dan Jalankan rencana, serta baris status di bawahnya" width="828" height="362">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada pohon jendela yang menerima nilai tersebut.

```go
func planCardExample() fluidui.Element {
	status := fluidui.NewText("Choose what happens to the plan", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPlanCard(fluidui.PlanCardProps{
			Text:    "# Apply config defaults before decoding\n\n1. Move `applyDefaults` ahead of `json.Unmarshal` in `LoadConfig`.\n2. Add a test for an empty path.\n3. Run `go test ./pkg/config/...`.",
			Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
			Buttons: []fluidui.PlanAction{
				{Value: "keep", Label: "Keep planning"},
				{Value: "implement", Label: "Implement plan", Primary: true},
			},
			OnAction: func(value string) { status.Widget.Text = "Chose: " + value },
		}).ID("plan"),
		status)
}
```

## API

### NewPlanCard

```go
func NewPlanCard(props PlanCardProps) Element
```

NewPlanCard adalah kartu yang memuat rencana dalam Markdown. Bagian kepalanya berisi lencana "Rencana" dan judul: heading pertama rencana, yang kemudian tidak disertakan dalam isi, atau "Rencana yang diajukan" jika rencana tidak memiliki heading. Rencana panjang yang melebihi 20 baris atau 900 karakter pada awalnya diciutkan menjadi sepuluh baris pertama yang memudar ke dalam kartu, dengan tombol "Bentangkan rencana" di bawahnya untuk menampilkan seluruh rencana dan "Ciutkan rencana" untuk menciutkannya kembali. Isi dapat dipilih dan disalin, sedangkan tautan dan tabelnya berfungsi seperti pada MarkdownView lainnya. Gunakan Into untuk mengakses \*PlanCard:

	var plan *fluidui.PlanCard
	fluidui.NewPlanCard(fluidui.PlanCardProps{
		Text:    proposal,
		Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
		Buttons: []fluidui.PlanAction{{Value: "implement", Label: "Implement plan", Primary: true}, {Value: "revise", Label: "Keep planning"}},
		OnAction: func(value string) {
			if value == "copy" {
				_ = view.Clipboard.WriteText(plan.Text())
			}
		},
	}).Into(&plan)

### PlanCardProps

```go
type PlanCardProps struct {
	Text     string
	Actions  []SelectOption
	Buttons  []PlanAction
	Expanded bool
	OnAction func(value string)
}
```

PlanCardProps mengonfigurasi PlanCard. Text adalah rencana dalam Markdown, misalnya rencana yang diajukan agen sebelum mulai bekerja. Actions mengisi menu "⋯" di bagian kepala kartu dengan tindakan yang dapat dilakukan terhadap rencana, seperti menyalinnya. Buttons berada di bagian bawah kartu untuk menentukan tindakan berikutnya, seperti "Jalankan rencana" dan "Lanjutkan perencanaan". OnAction menerima Value dari item menu atau tombol yang dipilih pengguna. Expanded membuat rencana panjang ditampilkan dalam keadaan terbuka sejak awal.

### PlanAction

```go
type PlanAction struct {
	Value, Label string
	Primary      bool
}
```

PlanAction adalah tombol di bagian bawah PlanCard, seperti "Jalankan rencana". Value adalah nilai yang diterima OnAction, sedangkan Label adalah teks yang dibaca pengguna; keduanya wajib diisi. Primary menampilkannya sebagai tombol default untuk tindakan yang paling sering dipilih.

### PlanCard

```go
type PlanCard struct {
	// contains filtered or unexported fields
}
```

PlanCard adalah rencana yang diajukan agen dalam bentuk kartu di linimasanya: judul, rencana dalam Markdown, dan tindakan yang dapat dilakukan pengguna terhadapnya.

#### Metode

```go
func (p *PlanCard) Expanded() bool
```

Expanded menunjukkan apakah seluruh rencana ditampilkan. Rencana pendek selalu ditampilkan seluruhnya.

```go
func (p *PlanCard) Long() bool
```

Long menunjukkan apakah rencana cukup panjang untuk diciutkan.

```go
func (p *PlanCard) Root() *Widget
```

Root mengembalikan kartu.

```go
func (p *PlanCard) SetExpanded(expanded bool)
```

SetExpanded menampilkan seluruh rencana atau menciutkan rencana panjang menjadi beberapa baris pertamanya.

```go
func (p *PlanCard) SetText(text string)
```

SetText mengganti rencana ketika rencana yang dialirkan bertambah panjang atau ketika versi revisinya diterima. Rencana yang menjadi panjang akan diciutkan, kecuali jika pengguna telah membentangkannya.

```go
func (p *PlanCard) Text() string
```

Text mengembalikan rencana persis seperti yang diberikan, termasuk judul dan seluruh isinya.

```go
func (p *PlanCard) Title() string
```

Title mengembalikan judul rencana, yaitu heading pertamanya atau "Rencana yang diajukan".

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPlanCard` dengan salah satu nama di atas.
