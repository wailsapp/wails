---
title: "Honeycomb"
description: "Honeycomb menampilkan satu nilai per ubin dalam kisi heksagon, dengan warna bergradasi dari nilai rendah ke tinggi, serta dilengkapi legenda dan tooltip yang menampilkan nama ubin saat penunjuk diarahkan ke atasnya. Pengguna dapat memilih ubin dengan penunjuk atau tombol panah, lalu mengaktifkannya dengan Enter atau Spasi. Berikan Colors atau ColorMap; jika tidak, komponen ini menggunakan warna bagan dari tema."
slug: "experimental/fluidui/reference/components/honeycomb"
sourcePath: "experimental/fluidui/reference/components/honeycomb.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/honeycomb-dark.webp?theme=dark" alt="Kisi berjudul yang terdiri atas ubin heksagonal, satu untuk setiap kota, yang masing-masing menampilkan jumlah pesanannya dan diberi gradasi dari ungu muda hingga ungu tua berdasarkan jumlah tersebut, dengan legenda dari 18 hingga 95 di bawahnya" width="737" height="471">
<img src="/assets/fluidui/reference/honeycomb-light.webp?theme=light" alt="Kisi berjudul yang terdiri atas ubin heksagonal, satu untuk setiap kota, yang masing-masing menampilkan jumlah pesanannya dan diberi gradasi dari ungu muda hingga ungu tua berdasarkan jumlah tersebut, dengan legenda dari 18 hingga 95 di bawahnya" width="737" height="471">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun dalam struktur jendela yang menerima nilai tersebut.

```go
func honeycombExample() fluidui.Element {
	orders := []fluidui.HoneycombTile{
		{Key: "lis", Label: "Lisbon", Value: 42}, {Key: "mad", Label: "Madrid", Value: 77},
		{Key: "par", Label: "Paris", Value: 95}, {Key: "ams", Label: "Amsterdam", Value: 61},
		{Key: "ber", Label: "Berlin", Value: 88}, {Key: "cph", Label: "Copenhagen", Value: 23},
		{Key: "rom", Label: "Rome", Value: 54}, {Key: "vie", Label: "Vienna", Value: 36},
		{Key: "prg", Label: "Prague", Value: 18}, {Key: "war", Label: "Warsaw", Value: 47},
		{Key: "sto", Label: "Stockholm", Value: 29}, {Key: "dub", Label: "Dublin", Value: 66},
	}
	return fluidui.NewHoneycomb(fluidui.HoneycombProps{
		Options: fluidui.HoneycombOptions{
			Title: "Orders by city",
			Tiles: orders,
			// Low to high: a sequential scale reads as more or less, where the
			// theme's chart colours, made for telling series apart, do not.
			Colors: []color.NRGBA{{R: 0x9d, G: 0x93, B: 0xe8, A: 0xff}, {R: 0x3b, G: 0x2a, B: 0xa8, A: 0xff}},
		},
	}).WithWidth(fluidui.Px(520)).WithHeight(fluidui.Px(340))
}
```

## API

### NewHoneycomb

```go
func NewHoneycomb(props HoneycombProps) Element
```

NewHoneycomb menggambar nilai sebagai bagan ubin heksagonal, dengan warna bergradasi dari nilai rendah ke tinggi, serta dilengkapi legenda, tooltip saat penunjuk diarahkan ke atasnya, dan pilihan yang dapat dipindahkan dengan papan ketik. Fungsi ini menyimpan salinan ubin.

### HoneycombProps

```go
type HoneycombProps struct {
	Options     HoneycombOptions
	Label       string
	Description string
	OnChange    func(HoneycombSelection)
	OnClear     func()
	OnActivate  func(HoneycombSelection)
}
```

HoneycombProps mengonfigurasi NewHoneycomb. Label dan Description memberi nama bagan untuk teknologi asistif; nilai default Label adalah judul. OnChange menerima pilihan baru, OnClear menerima penghapusan pilihan, dan OnActivate menerima penekanan Enter atau Spasi pada ubin yang dipilih.

### HoneycombOptions

```go
type HoneycombOptions struct {
	Tiles                               []HoneycombTile
	Title, Description                  string
	HideLegend, HideTooltip, HideValues bool
	Min, Max                            *float64
	Colors                              []color.NRGBA
	ColorMap                            func(value, min, max float64) color.NRGBA
	ValueFormat                         func(float64) string
	Selection                           *HoneycombSelection
	Hover                               *HoneycombSelection
}
```

HoneycombOptions mendeskripsikan bagan ubin heksagonal berbasis data. Nilai dipetakan ke warna menggunakan ColorMap jika ditetapkan, atau Colors jika tidak, dan jika keduanya tidak ditetapkan, menggunakan palet bagan dari tema. Colors diperlakukan sebagai gradien dari rendah ke tinggi dengan interpolasi linear. Min/Max dapat digunakan untuk mengganti domain nilai tersebut. Palet tema default dibalik dalam mode gelap agar nilai yang lebih besar tetap cerah.

Mengarahkan penunjuk ke ubin akan menampilkan detail sementara; klik atau navigasi papan ketik memperbarui Selection dengan peristiwa Change. Enter/Spasi memancarkan Commit. Tiles yang kosong merender status kosong secara eksplisit. Options dan data tidak boleh diubah selama Draw.

### HoneycombTile

```go
type HoneycombTile struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
}
```

HoneycombTile adalah satu nilai dalam tata letak ubin heksagonal. Key harus unik dan tidak boleh kosong; nilai default Label adalah Key. Color dan DarkColor dapat digunakan untuk mengganti pemetaan warna nilai bagi ubin ini. Alfa nol berarti "gunakan pemetaan".

### HoneycombSelection

```go
type HoneycombSelection struct {
	Index      int
	Key, Label string
	Value      float64
}
```

HoneycombSelection mengidentifikasi satu ubin berdasarkan indeks set data. Key, Label, dan Value diperbarui dari set data sehingga tidak pernah memuat nilai aplikasi yang kedaluwarsa.

### UI.HoneycombSelection

```go
func (ui *UI) HoneycombSelection(id string) (HoneycombSelection, bool)
```

HoneycombSelection mengembalikan ubin yang dipilih pada honeycomb dengan id tersebut, bukan ubin di bawah penunjuk, serta false jika tidak ada ubin yang dipilih.

### UI.SetHoneycombSelection

```go
func (ui *UI) SetHoneycombSelection(id string, index int) error
```

SetHoneycombSelection memilih ubin pada index dalam honeycomb dengan id tersebut dan memancarkan Change jika pilihan berubah. Berikan -1 untuk menghapus pilihan.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoneycomb` dengan nama mana pun di atas.
