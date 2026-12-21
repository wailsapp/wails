---
title: "Graf gaya"
description: "Graf gaya menggambar graf hubungan. Simpul saling menjauh dan sisi saling menarik hingga tata letak stabil. Pengguna dapat menyeret untuk menggeser, menggulir untuk memperbesar atau memperkecil, serta memilih simpul, dan setiap grup memiliki warnanya sendiri."
slug: "experimental/fluidui/reference/components/force-graph"
sourcePath: "experimental/fluidui/reference/components/force-graph.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/force-graph-dark.webp?theme=dark" alt="Graf tujuh paket Go berupa lingkaran berwarna yang dihubungkan oleh garis, dengan paket server dipilih dan sebuah baris di bawahnya menampilkan namanya" width="828" height="516">
<img src="/assets/fluidui/reference/force-graph-light.webp?theme=light" alt="Graf tujuh paket Go berupa lingkaran berwarna yang dihubungkan oleh garis, dengan paket server dipilih dan sebuah baris di bawahnya menampilkan namanya" width="828" height="516">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada pohon jendela yang menerima elemen tersebut.

```go
func forceGraphExample() fluidui.Element {
	status := fluidui.NewText("Choose a package", fluidui.TextProps{})
	graph := fluidui.NewForceGraph("packages", fluidui.ForceGraphProps{
		Label: "Package dependencies",
		Nodes: []fluidui.ForceGraphNode{
			{ID: "app", Label: "app", Group: "main"},
			{ID: "server", Label: "server", Group: "services"},
			{ID: "store", Label: "store", Group: "services"},
			{ID: "auth", Label: "auth", Group: "services"},
			{ID: "log", Label: "log", Group: "libraries"},
			{ID: "config", Label: "config", Group: "libraries"},
			{ID: "sql", Label: "sql", Group: "libraries"},
		},
		Edges: []fluidui.ForceGraphEdge{
			{From: "app", To: "server"}, {From: "app", To: "config"},
			{From: "server", To: "store"}, {From: "server", To: "auth"}, {From: "server", To: "log"},
			{From: "store", To: "sql"}, {From: "auth", To: "store"}, {From: "auth", To: "log"},
		},
		Selected: "server",
		OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
	})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		graph.Element.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(300), NoShrink: true}),
		status)
}
```

## API

### NewForceGraph

```go
func NewForceGraph(id string, props ForceGraphProps) *ForceGraph
```

NewForceGraph membuat elemen graf. Data awal divalidasi dan ditata saat elemen ditambahkan; data yang tidak valid menyebabkan AddTree mengembalikan kesalahan.

### ForceGraphProps

```go
type ForceGraphProps struct {
	Nodes       []ForceGraphNode
	Edges       []ForceGraphEdge
	Selected    string
	Label       string
	Description string
	NodeRadius  float64
	EdgeWidth   float64
	Colors      []color.NRGBA
	HideLabels  bool
	MinZoom     float64
	MaxZoom     float64
	OnSelect    func(string)
	OnActivate  func(string)
}
```

ForceGraphProps mengonfigurasi graf hubungan. Label dan Description digunakan sebagai nama grup dan petunjuk yang aksesibel. Colors dapat digunakan untuk mengganti palet warna bagan tema yang dipakai untuk grup. HideLabels menghapus label simpul, tetapi tetap mempertahankan nama yang aksesibel serta label saat penunjuk diarahkan atau simpul dipilih.

Penunjuk: seret ruang kosong untuk menggeser; gulir di atas graf untuk memperbesar atau memperkecil di sekitar penunjuk; klik simpul untuk memilihnya. Papan ketik: tombol panah memindahkan pilihan ke simpul terdekat dalam arah tersebut, Home/End melompat ke salah satu ujung, Enter/Space mengaktifkan simpul yang dipilih, dan Escape menghapus pilihan atau mengatur ulang tampilan.

### ForceGraphNode

```go
type ForceGraphNode struct {
	ID, Label, Group string
	Color            color.NRGBA
	Radius           float64
}
```

ForceGraphNode adalah satu simpul yang dimiliki aplikasi. ID harus tidak kosong dan unik. Label secara bawaan menggunakan ID. Group memilih warna palet; Color menggantinya. Radius dinyatakan dalam unit tata letak tanpa penskalaan (0 menggunakan ForceGraphProps.NodeRadius).

### ForceGraphEdge

```go
type ForceGraphEdge struct {
	ID, From, To, Label string
	Weight              float64
	Color               color.NRGBA
	Width               float64
}
```

ForceGraphEdge menghubungkan dua ID simpul. ID dan Label bersifat opsional. Weight menskalakan kekuatan pegas (0 menggunakan 1); Width mengganti lebar garis sisi.

### ForceGraph

```go
type ForceGraph struct {
	Element Element
	// contains filtered or unexported fields
}
```

ForceGraph menyimpan komponen graf beserta metode pengontrolnya. Semua metode harus dijalankan pada goroutine UI. Element memasang graf dalam tata letak normal.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewForceGraph` dengan salah satu nama di atas.
