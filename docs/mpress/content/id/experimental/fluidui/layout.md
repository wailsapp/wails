---
title: "Tata letak"
description: "Atur jendela FluidUI: baris dan kolom, jarak, ukuran, pembungkusan, kisi, pengguliran, dan layar sempit."
slug: "experimental/fluidui/layout"
sourcePath: "experimental/fluidui/layout.md"
---

Tata letak di FluidUI menggunakan flexbox seperti dalam CSS, tanpa lembar gaya. Anda menempatkan elemen dalam baris dan kolom, lalu memanggil metode pada elemen tersebut untuk mengatur jarak dan ukurannya. Jika Anda belum membuat jendela, mulai dengan [Mulai cepat](/experimental/fluidui/first-app/).

## Baris dan kolom

`fluidui.FlexRow` menata elemen anaknya dari kiri ke kanan, sedangkan `fluidui.FlexColumn` dari atas ke bawah. Keduanya menerima berapa pun jumlah elemen, termasuk baris dan kolom lain:

```go
fluidui.FlexColumn(
	fluidui.Text("Delete this file?"),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Delete").Variant(fluidui.Destructive),
	).Gap(8),
).Gap(12).Padding(24)
```

Elemen terluar memenuhi jendela, kecuali jika Anda memberinya lebar atau tinggi tersendiri.

@image{light="/assets/fluidui/guides/layout-rows-columns-light.webp" dark="/assets/fluidui/guides/layout-rows-columns-dark.webp" alt="Di sebelah kiri, FlexRow dengan kotak 1, 2, dan 3 yang berjajar berdampingan; di sebelah kanan, FlexColumn dengan kotak yang sama tersusun vertikal"}

## Celah dan pengisi

`Gap` adalah ruang di antara elemen anak. `Padding` adalah ruang di sisi dalam tepi elemen, sedangkan `Margin` adalah ruang di sisi luarnya. Ukuran menggunakan piksel logis sehingga tampil sama pada layar berkepadatan tinggi.

`Padding` dan `Margin` menerima satu nilai untuk semua sisi; dua nilai, masing-masing untuk atas dan bawah lalu kiri dan kanan; atau empat nilai untuk atas, kanan, bawah, dan kiri. Jumlah nilai lainnya akan diabaikan. `GapXY(row, column)` memberikan celah yang berbeda untuk baris dan kolom.

@image{light="/assets/fluidui/guides/layout-gap-padding-light.webp" dark="/assets/fluidui/guides/layout-gap-padding-dark.webp" alt="Satu baris berisi tiga kotak di dalam kontainer berarsir: pita selebar 24 piksel di sekelilingnya ditandai sebagai Padding(24), sedangkan ruang selebar 12 piksel di antaranya ditandai sebagai Gap(12)"}

## Rangkaian metode dan FlexStyle

Panduan ini merangkai pemanggilan metode. Halaman [komponen](/experimental/fluidui/reference/components/) sering kali menggunakan `fluidui.NewFlex` dengan `fluidui.FlexStyle` sebagai gantinya. Keduanya menghasilkan hal yang sama:

```go
fluidui.FlexColumn(title).Gap(12).Padding(24).Align(fluidui.AlignCenter)

fluidui.NewFlex(fluidui.FlexStyle{
	Direction:  fluidui.Column,
	Gap:        12,
	Padding:    fluidui.AllEdges(24),
	AlignItems: fluidui.AlignCenter,
}, title)
```

| Metode | Kolom `FlexStyle` |
| --- | --- |
| `FlexRow`, `FlexColumn` | `Direction: fluidui.Row` atau `fluidui.Column` |
| `Gap(12)` | `Gap: 12` |
| `Padding(24)` | `Padding: fluidui.AllEdges(24)` |
| `Align(a)` | `AlignItems: a` |
| `AlignSelf(a)` | `AlignSelf: a` |
| `Justify(j)` | `Justify: j` |
| `Wrap()` | `Wrap: fluidui.Wrap` |
| `Grow(1)` | `Grow: 1` |
| `NoShrink()` | `NoShrink: true` |
| `Basis(l)`, `Width(l)`, `Height(l)` | `Basis: l`, `Width: l`, `Height: l` |

`FlexStyle` yang dibiarkan kosong adalah baris. `WithFlex(style)` mengganti seluruh gaya tata letak elemen, sehingga kolom yang tidak Anda sertakan akan diatur ulang. Untuk mengubah satu hal saja, gunakan metode yang sesuai.

## Ukuran

Secara default, ukuran elemen mengikuti kebutuhan kontennya. Ukuran dinyatakan sebagai `fluidui.Length`:

- `fluidui.Px(280)` adalah jumlah piksel logis yang tetap.
- `fluidui.Percent(50)` adalah setengah ukuran induknya. Tulis `50`, bukan `0.5`.
- `fluidui.TextPx(32)` menyerupai `Px`, tetapi membesar mengikuti ukuran teks sistem. Gunakan untuk tinggi kontrol yang memuat teks.

Teruskan satu nilai ke `Width`, `Height`, `MinWidth`, `MaxWidth`, `MinHeight`, atau `MaxHeight`. Tersedia juga metode pintasan:

| Metode | Fungsi |
| --- | --- |
| `Size(48, 48)` | Mengatur lebar dan tinggi dalam piksel |
| `Fluid()` | Lebar sebesar 100% |
| `Fill()` | Lebar dan tinggi sebesar 100% |

@image{light="/assets/fluidui/guides/layout-sizing-light.webp" dark="/assets/fluidui/guides/layout-sizing-dark.webp" alt="Empat bilah dalam kontainer yang sama: satu hanya selebar labelnya, satu selebar 280 piksel, satu selebar setengah kontainer, dan satu memenuhi kontainer dengan Fluid()"}

## Membesar dan menyusut

Dalam baris atau kolom, `Grow` membagikan ruang yang tersisa. Elemen dengan `Grow(2)` memperoleh dua kali lipat bagian ruang dibandingkan elemen dengan `Grow(1)`. `Basis` adalah ukuran awal elemen sepanjang baris atau kolom sebelum ruang dibagikan.

Untuk membuat kolom dengan lebar yang sama, apa pun isinya, tetapkan ukuran awal masing-masing ke nol:

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("One")).Grow(1).Basis(fluidui.Px(0)),
	fluidui.Card(fluidui.Text("A much longer second card")).Grow(1).Basis(fluidui.Px(0)),
).Gap(12)
```

Jika ruang tidak mencukupi, elemen akan menyusut. Elemen dapat menyusut hingga tidak memiliki ukuran, jadi tetapkan `MinWidth` atau `MinHeight` jika hal itu penting, atau panggil `NoShrink` agar ukuran elemen tetap dipertahankan:

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("Fixed")).Width(fluidui.Px(120)).NoShrink(),
	fluidui.Card(fluidui.Text("The rest")).Grow(1),
).Gap(12)
```

@image{light="/assets/fluidui/guides/layout-grow-light.webp" dark="/assets/fluidui/guides/layout-grow-dark.webp" alt="Tiga baris: dua kotak yang membesar sama rata dari ukuran dasar nol; sebuah kotak di samping kotak lain yang membesar dua kali lebih cepat sehingga menjadi lebih lebar; serta kotak tetap selebar 120 piksel yang tidak menyusut, di samping kotak lain yang membesar mengisi ruang yang tersisa"}

## Perataan

`Justify` menempatkan elemen anak di sepanjang baris atau kolom. `Align` menempatkannya pada sumbu melintang. Keduanya ditetapkan pada elemen induk.

- `Justify`: `JustifyStart`, `JustifyCenter`, `JustifyEnd`, `SpaceBetween`, `SpaceAround`, dan `SpaceEvenly`.
- `Align`: `AlignStretch`, `AlignStart`, `AlignCenter`, `AlignEnd`, dan `AlignBaseline`. Jika tidak ada yang ditetapkan, elemen anak akan direntangkan pada sumbu melintang.

Setiap nama berada dalam paket `fluidui`, seperti pada `fluidui.SpaceBetween`. `AlignSelf` memungkinkan satu elemen anak memiliki perataan yang berbeda dari elemen lainnya, sedangkan `Center()` memusatkan elemen anak pada kedua sumbu.

@image{light="/assets/fluidui/guides/layout-justify-light.webp" dark="/assets/fluidui/guides/layout-justify-dark.webp" alt="Enam baris yang masing-masing berisi tiga kotak, ditempatkan sepanjang baris dengan JustifyStart, JustifyCenter, JustifyEnd, SpaceBetween, SpaceAround, dan SpaceEvenly"}

@image{light="/assets/fluidui/guides/layout-align-light.webp" dark="/assets/fluidui/guides/layout-align-dark.webp" alt="Empat baris yang masing-masing berisi tiga kotak dengan tinggi berbeda, ditempatkan melintang terhadap arah baris dengan AlignStretch, yang membuatnya memenuhi tinggi baris, AlignStart, AlignCenter, dan AlignEnd"}

## Pembungkusan

`Wrap()` memungkinkan baris berlanjut ke baris baru saat elemen anaknya tidak muat. Berikan `Basis` kepada setiap elemen anak sebagai lebar yang diinginkannya, serta `Grow(1)` untuk memenuhi barisnya.

@image{light="/assets/fluidui/guides/layout-wrap-light.webp" dark="/assets/fluidui/guides/layout-wrap-dark.webp" alt="Tujuh kotak dalam satu baris dengan Wrap(): empat kotak muat pada baris pertama dan tiga kotak berlanjut ke baris kedua; kotak-kotak pada setiap baris membesar untuk memenuhi baris tersebut"}

## Kisi

Untuk baris dan kolom yang saling sejajar, gunakan `fluidui.NewGrid`. Tentukan lebar setiap kolom, lalu elemen anak akan mengisi sel secara berurutan:

```go
fluidui.NewGrid(fluidui.GridStyle{
	Columns: []fluidui.GridTrack{fluidui.FixedTrack(120), fluidui.FractionTrack(1)},
},
	fluidui.Text("Name"),
	fluidui.Input().Fluid(),
	fluidui.Text("Email"),
	fluidui.Input().Fluid(),
	fluidui.Button("Save").InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1}),
).Gap(12)
```

@image{light="/assets/fluidui/guides/layout-grid-light.webp" dark="/assets/fluidui/guides/layout-grid-dark.webp" alt="Formulir yang dibuat oleh contoh grid: label Name dan Email berada dalam kolom selebar 120 piksel di samping kolom input yang mengisi ruang tersisa, dengan tombol Save membentang di kedua kolom di bawahnya"}

`FixedTrack` adalah lebar dalam piksel, `FractionTrack` adalah bagian dari ruang yang tersisa, dan
`ContentTrack` selebar kontennya. `InGrid` menempatkan satu anak. Kolom dihitung mulai dari satu, dan
`ColumnSpan` sebesar `-1` membentang hingga kolom terakhir.

## Pengguliran

Jendela tidak dapat bergulir dengan sendirinya. Tempatkan konten yang mungkin tidak muat di dalam `fluidui.ScrollArea`:

```go
fluidui.ScrollArea(
	fluidui.FlexColumn(rows...).Gap(8).Fluid(),
).Fill()
```

- Area gulir dimulai dengan ukuran 300 × 200. Berikan ukuran dengan `Fill`, `Size`, atau `Height`.
- Tempatkan satu baris atau kolom di dalamnya, lalu tambahkan semua elemen lainnya ke baris atau kolom tersebut.
- Lebar konten hanya sebesar yang dimintanya, jadi tambahkan `Fluid()` agar konten memenuhi area.

Untuk daftar rekaman yang panjang, gunakan `fluidui.List`. Komponen ini dapat bergulir dengan sendirinya dan hanya membuat baris yang terlihat: lihat [aplikasi catatan](/experimental/fluidui/notes-app/).

## Jendela sempit dan ponsel

Tata letak yang sama berjalan di desktop dan ponsel, jadi izinkan pembungkusan. Program ini memiliki bilah samping di sebelah beberapa kartu. Dalam jendela lebar, keduanya tampil berdampingan. Jika ruang tidak cukup untuk keduanya, konten berpindah ke bawah bilah samping:

<!-- compile: layout -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// bookCard is one book in the list.
func bookCard(title, author string) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(title).Weight(600),
		fluidui.Text(author).FontSize(12).Muted(),
	).Gap(4).Padding(16).Basis(fluidui.Px(180)).Grow(1)
}

func library() fluidui.Element {
	sidebar := fluidui.FlexColumn(
		fluidui.Text("Library").FontSize(20).Weight(700),
		fluidui.Button("All books").Variant(fluidui.Secondary),
		fluidui.Button("Reading now").Variant(fluidui.Ghost),
		fluidui.Button("Finished").Variant(fluidui.Ghost),
	).Gap(8).Padding(16).Basis(fluidui.Px(200)).Grow(1).
		Background(fluidui.Solid(fluidui.ColorMuted))

	content := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("All books").FontSize(24).Weight(600),
			fluidui.Button("Add book"),
		).Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(12),
		fluidui.FlexRow(
			bookCard("Middlemarch", "George Eliot"),
			bookCard("Kindred", "Octavia E. Butler"),
			bookCard("Stoner", "John Williams"),
			bookCard("Beloved", "Toni Morrison"),
			bookCard("Orlando", "Virginia Woolf"),
		).Wrap().Gap(12),
	).Gap(16).Padding(24).Basis(fluidui.Px(400)).Grow(4)

	return fluidui.ScrollArea(
		fluidui.FlexRow(sidebar, content).Wrap().Fluid().MinHeight(fluidui.Percent(100)),
	).Fill()
}

func main() {
	app := application.New(application.Options{
		Name: "Library",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Library", Width: 900, Height: 560,
		Content: window.Content(library),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- Bilah samping meminta 200 piksel dan konten meminta 400. Jika lebar jendela kurang dari 600, `Wrap` menempatkannya pada dua baris. Setelah itu, `Grow` merentangkan masing-masing elemen selebar jendela.
- Dalam jendela lebar, konten membesar empat kali lebih banyak daripada bilah samping.
- Kartu dibungkus dengan cara yang sama, menjadi tiga, dua, atau satu kartu per baris.
- `MinHeight(fluidui.Percent(100))` membuat tinggi halaman setidaknya sama dengan tinggi jendela.

Untuk melihat tata letak sempit tanpa mengubah ukuran jendela, ambil gambarnya:

```sh
wails3 shot --width 390 --height 800
```

[Ponsel dan tablet](/experimental/fluidui/mobile/) menjelaskan cara menjalankannya pada perangkat.

Berikutnya: [Status dan pengikatan](/experimental/fluidui/state/).
