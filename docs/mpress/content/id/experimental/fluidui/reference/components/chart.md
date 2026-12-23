---
title: "Bagan"
description: "Bagan memplot angka sebagai bagan garis, area, batang, lingkaran, donat, dan radial, atau sebagai peta pohon. Bagan memiliki sumbu, legenda, dan tooltip, serta memungkinkan pengguna memilih nilai dengan penunjuk atau papan ketik."
slug: "experimental/fluidui/reference/components/chart"
sourcePath: "experimental/fluidui/reference/components/chart.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/chart-dark.webp?theme=dark" alt="Bagan batang kunjungan bulanan selama enam bulan, dengan batang Web berwarna biru dan batang Mobile kedua untuk setiap bulan, legenda, serta garis di bawahnya" width="800" height="459">
<img src="/assets/fluidui/reference/chart-light.webp?theme=light" alt="Bagan batang kunjungan bulanan selama enam bulan, dengan batang Web berwarna biru dan batang Mobile kedua untuk setiap bulan, legenda, serta garis di bawahnya" width="800" height="459">
</figure>

## Contoh

Berikut adalah kode yang menggambar ilustrasi di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func chartExample() fluidui.Element {
	status := fluidui.NewText("Choose a point or bar", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewChart(fluidui.ChartProps{
			Options: fluidui.ChartOptions{
				Type:   fluidui.ChartBar,
				Title:  "Visits per month",
				Labels: []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"},
				Series: []fluidui.ChartSeries{
					{Key: "web", Label: "Web", Values: []float64{186, 305, 237, 173, 209, 314}},
					{Key: "mobile", Label: "Mobile", Values: []float64{80, 200, 120, 190, 130, 140}},
				},
			},
			OnChange: func(s fluidui.ChartSelection) {
				status.Widget.Text = fmt.Sprintf("%s, %s: %.0f", s.Label, s.SeriesKey, s.Value)
			},
		}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(280), NoShrink: true}),
		status)
}
```

## API

### NewChart

```go
func NewChart(props ChartProps) Element
```

NewChart memiliki salinan set data dan merender geometri bagan GPU native.

### ChartProps

```go
type ChartProps struct {
	Options  ChartOptions
	OnChange func(ChartSelection)
	OnClear  func()
}
```

### ChartOptions

```go
type ChartOptions struct {
	Type   ChartType
	Labels []string
	Series []ChartSeries
	// Nodes is the hierarchy rendered by ChartTreemap. A branch is sized by the
	// sum of its positive children, or by its own Value when that is larger.
	// Nonpositive leaves are omitted; negative values are rejected. Colors
	// optionally supplies the top-level palette.
	Nodes                             []ChartNode
	Title, Description                string
	HideAxes, HideLegend, HideTooltip bool
	Min, Max                          *float64
	Colors                            []color.NRGBA
	ValueFormat                       func(float64) string
	Selection                         *ChartSelection

}
```

ChartOptions mendeskripsikan data kategoris. Bagan garis, area, dan batang berkelompok menerima beberapa seri. Bagan lingkaran, donat, dan radial menerima satu seri nonnegatif; Colors secara opsional menyediakan satu warna untuk setiap kategori. Bagan radial menampilkan setiap nilai sebagai busur progres konsentris terhadap Max (atau nilai terbesar). Bagan peta pohon menggunakan Nodes sebagai pengganti Labels dan Series, dengan menyusun nilai hierarkis menjadi persegi panjang bersarang.

Domain Kartesius mencakup nol kecuali Min/Max mengganti batasnya. Sumbu, legenda, dan tooltip ditampilkan secara default. Pilihan diperbarui saat pengguna mengeklik atau melakukan navigasi dengan papan ketik; sorotan saat penunjuk diarahkan bersifat sementara. Change membawa ChartSelection, atau nil ketika Escape menghapus pilihan. Options dan data tidak boleh dimutasi selama Draw.

### ChartSeries

```go
type ChartSeries struct {
	Key, Label       string
	Values           []float64
	Color, DarkColor color.NRGBA
}
```

ChartSeries memetakan satu nilai ke setiap entri ChartOptions.Labels. Jika warna tidak ditentukan, palet tema akan digunakan; DarkColor secara opsional menggantikan Color dalam mode gelap.

### ChartType

```go
type ChartType string
```

ChartType memilih geometri bagan native. Nilai nolnya adalah bagan garis.

```go
const (
	ChartLine    ChartType = "line"
	ChartArea    ChartType = "area"
	ChartBar     ChartType = "bar"
	ChartPie     ChartType = "pie"
	ChartDonut   ChartType = "donut"
	ChartRadial  ChartType = "radial"
	ChartTreemap ChartType = "treemap"
)
```

### ChartNode

```go
type ChartNode struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
	Children         []ChartNode
}
```

ChartNode adalah satu persegi panjang dalam hierarki ChartTreemap. Key tidak boleh kosong dan harus unik di seluruh pohon; nilai default Label adalah Key. Value nonpositif milik simpul daun beserta persegi panjangnya tidak ditampilkan. Ukuran simpul cabang ditentukan oleh jumlah nilai anak-anaknya, atau oleh Value miliknya sendiri jika lebih besar, sehingga selisihnya menjadi ruang tanpa label. Color dan DarkColor memberi rona pada simpul beserta turunannya, kecuali jika suatu turunan menentukan warnanya sendiri.

### ChartSelection

```go
type ChartSelection struct {
	Index, Series    int
	Label, SeriesKey string
	Value            float64
	Key, Path        string
}
```

ChartSelection mengidentifikasi nilai aktual, bukan koordinat layar. Indeks menjadi acuan utama; label dan Value diperbarui dari set data. Pilihan peta pohon juga membawa Key simpul dan Path dari akar ke simpul tersebut.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewChart` dengan salah satu nama di atas.
