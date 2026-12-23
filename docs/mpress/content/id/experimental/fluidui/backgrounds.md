---
title: "Latar belakang"
description: "Berikan warna, gradien, atau gambar pada kontainer apa pun, dari Go maupun tampilan JSON, dengan warna tema yang mengikuti mode terang dan gelap"
slug: "experimental/fluidui/backgrounds"
sourcePath: "experimental/fluidui/backgrounds.md"
---

Setiap elemen dapat memiliki warna, gradien, atau gambar di belakangnya, cukup dalam satu baris:

<!-- compile: note -->
```go
func note() fluidui.Element {
	return fluidui.Card(fluidui.Text("Notes")).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12)
}
```

@image{light="/assets/fluidui/bg-note-light.webp" dark="/assets/fluidui/bg-note-dark.webp" alt="Kartu dengan warna redup sebagai latar belakang" expand}

@note{type="caution" title="Eksperimental"}
FluidUI adalah eksperimen yang harus diaktifkan secara eksplisit. [Aktifkan](/experimental/fluidui/#turn-it-on) sebelum mengikuti halaman ini.
@end

`Background` adalah tampilan visual, bukan tata letak: ini tidak mengubah ukuran elemen. `Fill` adalah pengubah tata letak dan tidak berkaitan dengan hal ini.

Pada `Card`, `Dialog`, `Sheet`, `Popover`, atau `HoverCard`, `Background` hanya mengganti isi latar. Bingkai, bayangan, dan sudut dari skin tetap dipertahankan serta mengikuti perubahan skin atau tema.

## Program lengkap

Berikut adalah aplikasi lengkap dengan dua latar belakang, satu warna tema pada kartu, dan satu gradien pada banner:

<!-- compile: background -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Card(fluidui.Text("A note").Weight(600)).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12),
			fluidui.FlexColumn().Height(fluidui.Px(120)).Fluid().Radius(16).
				Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))).Shadow(fluidui.Elevation(2)...),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "background",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "background", Width: 420, Height: 320,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/bg-background-light.webp" dark="/assets/fluidui/bg-background-dark.webp" alt="Program lengkap yang sedang berjalan: kartu dengan warna tema redup dan banner berisi gradien dari warna primer ke ungu, disertai bayangan" expand}

### Fungsi isi latar

`fluidui.Solid` menghasilkan satu warna, `fluidui.LinearFill` menghasilkan gradien pada sudut CSS, dan `fluidui.RadialFill` menghasilkan gradien dari tengah. `fluidui.BitmapFill` menutupi kotak dengan gambar, sedangkan `fluidui.TileFill` mengulang gambar; keduanya dapat ditempatkan di atas warna dengan `Over`. `Background`, `Radius`, `Border`, dan `Shadow` dapat digunakan dalam urutan apa pun, dan tidak satu pun mengubah tata letak. `fluidui.ColorPrimary` dan warna tema lainnya mengikuti mode terang dan gelap, termasuk saat digunakan sebagai titik henti gradien. `Background` pada `Card` atau `Dialog` mengganti isi latarnya, sementara skin mempertahankan bingkai, bayangan, dan sudutnya kecuali Anda juga mengaturnya. Elemen anak tidak dipotong mengikuti sudut membulat kecuali Anda memanggil `ClipContent`.

### Jalankan semua contoh

Untuk melihat semua yang ada di halaman ini dalam satu jendela, jalankan perintah berikut dari `v3`:

```sh
go run ./internal/fluidui/examples/backgrounds
```

## Warna

`fluidui.Solid` menerima `color.Color` apa pun atau warna tema yang mengikuti tema:

<!-- compile: solid -->
```go
func solid() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.RGB(0x1e3a8a))),
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.ColorPrimary)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-solid-light.webp" dark="/assets/fluidui/bg-solid-dark.webp" alt="Dua kotak, satu dengan warnanya sendiri dan satu dengan warna primer tema" expand}

Warna tema dicari setiap kali digambar, sehingga mode terang dan gelap tidak memerlukan kode tambahan dari Anda. Tersedia satu warna tema untuk masing-masing `ColorBackground`, `ColorForeground`, `ColorCard`, `ColorPopover`, `ColorPrimary`, `ColorSecondary`, `ColorMuted`, `ColorMutedForeground`, `ColorAccent`, `ColorDestructive`, `ColorBorder`, dan `ColorSidebar`. Nilai yang diambil dari tema dalam Go, seperti `theme.Primary`, adalah warna biasa dan tidak berubah.

## Gradien

`fluidui.LinearFill` menerima sudut dalam derajat CSS: 0 mengarah ke atas, 90 ke kanan, dan 180 ke bawah. `fluidui.RadialFill` adalah elips bawaan CSS yang berawal dari tengah. Keduanya menerima dua hingga delapan warna dengan jarak merata, dan warna tema dapat digunakan sebagai titik henti:

<!-- compile: gradients -->
```go
func gradients() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))),
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.RadialFill(fluidui.RGB(0xfde68a), fluidui.RGB(0xf97316))),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-gradients-light.webp" dark="/assets/fluidui/bg-gradients-dark.webp" alt="Gradien linear dari warna primer ke ungu dan gradien radial dari warna ambar" expand}

### Titik henti gradien

`fluidui.Stop` menempatkan warna pada posisi dari 0 hingga 1, sedangkan jarak warna di sekitarnya diatur sebagaimana CSS mengaturnya. Dua titik henti pada posisi yang sama menghasilkan tepi yang tegas:

<!-- compile: stops -->
```go
func stops() fluidui.Element {
	return fluidui.FlexColumn().Size(240, 40).Background(fluidui.LinearFill(90,
		fluidui.RGB(0x0ea5e9), fluidui.Stop(.4, fluidui.RGB(0x0ea5e9)), fluidui.Stop(.4, fluidui.ColorAccent), fluidui.ColorAccent))
}
```

@image{light="/assets/fluidui/bg-stops-light.webp" dark="/assets/fluidui/bg-stops-dark.webp" alt="Bilah progres yang digambar dengan titik henti gradien" expand}

Untuk kebutuhan lainnya, atur sendiri `fluidui.Paint{Gradient: &fluidui.Gradient{...}}`. `fluidui.Gradient` dapat dimulai dan diakhiri di mana saja dalam kotak, dan jenis `CircleGradient`-nya merupakan lingkaran sempurna dalam kotak berbentuk apa pun.

## Gambar

`fluidui.BitmapFill` menutupi kotak dengan gambar yang dipotong agar mempertahankan bentuknya dan diposisikan di tengah, sesuai untuk foto. `fluidui.TileFill` mengulang gambar pada ukuran aslinya, sesuai untuk pola. Muat bitmap sekali lalu gunakan bersama:

<!-- compile: setup -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

var photo, paper *fluidui.Bitmap

func main() {
	var err error
	if photo, err = fluidui.LoadBitmap("photo.jpg"); err != nil {
		log.Fatal(err)
	}
	if paper, err = fluidui.LoadBitmap("paper.png"); err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Backgrounds",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Backgrounds", Width: 720, Height: 480,
		Content: window.Content(images),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

<!-- compile: images -->
```go
func images() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
		fluidui.FlexColumn().Size(240, 160).Background(fluidui.TileFill(paper)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-images-light.webp" dark="/assets/fluidui/bg-images-dark.webp" alt="Foto yang menutupi kotak bersudut membulat dan pola kertas yang diulang memenuhi kotak lain" expand}

### Penyesuaian, pengulangan, dan posisi

`Fit` menerima `fluidui.ImageFit` yang sama seperti gambar, `Repeat` menerima `fluidui.Repeat`, `fluidui.RepeatX`, `fluidui.RepeatY`, atau `fluidui.NoRepeat`, dan `Position` menempatkan gambar seperti persentase CSS, mulai dari 0,0 di kiri atas hingga 1,1 di kanan bawah. Setiap fungsi mengembalikan paint baru, sehingga satu bitmap dapat digunakan dengan berbagai cara:

<!-- compile: placed -->
```go
func placed() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.BitmapFill(photo).Position(.5, 0))
}
```

@image{light="/assets/fluidui/bg-placed-light.webp" dark="/assets/fluidui/bg-placed-dark.webp" alt="Banner yang menampilkan bagian atas foto" expand}

<!-- compile: band -->
```go
func band() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.TileFill(paper).Repeat(fluidui.RepeatX))
}
```

@image{light="/assets/fluidui/bg-band-light.webp" dark="/assets/fluidui/bg-band-dark.webp" alt="Pola kertas yang hanya diulang sepanjang satu pita" expand}

### Gambar yang disertakan dalam aplikasi

`fluidui.LoadBitmap` membaca berkas saat aplikasi berjalan, sehingga berkas tersebut harus didistribusikan bersama aplikasi. Untuk menyertakan gambar di dalam aplikasi, sematkan gambar dengan paket `embed` milik Go, lalu dekode dengan `fluidui.DecodeBitmap` yang menerima pembaca apa pun. Gambar tersebut kemudian berada di dalam biner, ke mana pun biner dipindahkan:

<!-- compile: embedded -->
```go
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// pictures is the images folder beside this file, built into the application.
//
//go:embed images
var pictures embed.FS

// picture decodes one of them. PNG, JPEG and GIF need nothing more.
func picture(name string) *fluidui.Bitmap {
	file, err := pictures.Open("images/" + name)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	bitmap, err := fluidui.DecodeBitmap(file)
	if err != nil {
		log.Fatalf("%s: %v", name, err)
	}
	return bitmap
}

func main() {
	photo, paper := picture("photo.jpg"), picture("paper.png")
	content := func() fluidui.Element {
		return fluidui.FlexRow(
			fluidui.FlexColumn().Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
			fluidui.FlexColumn().Size(240, 160).Background(fluidui.TileFill(paper)),
		).Gap(8).Padding(24)
	}
	app := application.New(application.Options{
		Name: "Embedded",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Embedded", Width: 560, Height: 240,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Dekode setiap gambar satu kali seperti di sini, lalu gunakan bitmapnya bersama. `Background` yang merujuk kepadanya tidak menambah biaya. Gambar dalam tampilan disertakan secara otomatis. Lihat [Dalam tampilan](#dalam-tampilan).

### Cara gambar dirender

Dengan `fluidui.ImageNone`, satu piksel logis gambar sama dengan satu piksel gambar, dan inilah yang digunakan oleh `TileFill`. Untuk gambar besar dalam kotak kecil, hanya versi yang telah diperkecil sesuai kebutuhan kotak yang diunggah satu kali, sehingga gambar tetap stabil dan biayanya sesuai ukuran kotak. Bitmap digambar pada ukuran yang ditampilkan kotak. Versi yang diperkecil dibuat saat pertama kali diperlukan, lalu disimpan.

## Lapisan

Seperti pada CSS, sebuah paint memuat warna, gradien di atas warna tersebut, dan gambar di atas keduanya. `Over` menumpuk satu paint di atas paint lain, sehingga gambar atau titik henti yang transparan memperlihatkan apa yang ada di bawahnya:

<!-- compile: layers -->
```go
func layers() fluidui.Element {
	scrim := fluidui.LinearFill(180, color.NRGBA{}, color.NRGBA{A: 180})
	return fluidui.FlexColumn(fluidui.Text("Welcome")).Size(320, 120).Padding(16).
		Background(fluidui.BitmapFill(paper).Over(scrim.Over(fluidui.Solid(fluidui.ColorCard)))).Radius(16)
}
```

@image{light="/assets/fluidui/bg-layers-light.webp" dark="/assets/fluidui/bg-layers-dark.webp" alt="Gambar di atas warna dalam beberapa lapisan" expand}

## Bingkai, bayangan, dan radius

`Border` dan `Shadow` dapat digunakan bersama `Background` dan `Radius` dalam urutan apa pun. Bingkai menerima paint, sehingga dapat berupa gradien, tetapi tidak dapat berupa gambar. Jika berupa gambar, `AddTree` mengembalikan galat yang menjelaskan hal tersebut. `fluidui.Elevation` membuat bayangan dari suatu tingkat. Pada widget yang menggambar panel, masing-masing mengganti bagian panel terkait dan menyerahkan bagian lainnya kepada skin.

<!-- compile: framed -->
```go
func framed() fluidui.Element {
	return fluidui.FlexColumn().Size(200, 120).
		Radius(14).
		Background(fluidui.Solid(fluidui.ColorCard)).
		Border(1, fluidui.Solid(fluidui.ColorBorder)).
		Shadow(fluidui.Elevation(2)...)
}
```

@image{light="/assets/fluidui/bg-framed-light.webp" dark="/assets/fluidui/bg-framed-dark.webp" alt="Kartu dengan bingkai, bayangan, dan sudut membulatnya sendiri" expand}

`WithSurface` mengatur seluruh `fluidui.SurfaceStyle` sekaligus dan mengganti semua yang sebelumnya ada, termasuk panel dari skin.

## Potong elemen anak mengikuti sudut

Tidak ada yang dipotong kecuali Anda memintanya. `ClipContent` menjaga elemen anak tetap berada di dalam kotak membulat elemen induk, sehingga gambar atau elemen anak yang memenuhi area hingga tepi berhenti di sudut:

<!-- compile: clipped -->
```go
func clipped() fluidui.Element {
	return fluidui.Card(
		fluidui.Image(photo).Fit(fluidui.ImageCover).Fluid().Height(fluidui.Px(120)),
		fluidui.Text("A long way down"),
	).Padding(0).ClipContent()
}
```

@image{light="/assets/fluidui/bg-clipped-light.webp" dark="/assets/fluidui/bg-clipped-dark.webp" alt="Foto yang dipotong mengikuti sudut membulat kartunya, di atas sebuah keterangan" expand}

Sudut yang digunakan adalah `Radius` milik elemen atau sudut panel yang digambar oleh skin-nya. Elemen anak berhenti di sisi dalam bingkai sehingga bingkai tetap utuh, sedangkan bayangan elemen berada di luar area pemotongan. Klik pada bagian yang terpotong tidak diteruskan ke elemen anak. Tata letak tidak berubah, dan elemen anak yang membuka overlay tetap membukanya di atas semua elemen.

## Dalam tampilan

Dalam tampilan JSON, `background` menerima nilai yang sama dengan CSS untuk warna, `linear-gradient(...)`, `radial-gradient(...)`, dan `url(file)`:

<!-- view: gradient -->
```json
{ "id": "banner", "type": "column", "style": {
  "height": "120px", "border-radius": "12px",
  "background": "linear-gradient(135deg, var(--w-accent), #7c3aed)"
} }
```

### Gambar dalam tampilan

`url(file)` menentukan nama file dari folder tampilan. Simpan gambar di folder
`views/assets` milik proyek dan beri nama sebagai `url(assets/photo.jpg)`. Folder tersebut disematkan bersama
tampilan, sehingga gambar juga tersedia dalam aplikasi hasil build. File PNG, JPEG, dan GIF yang berada tepat di samping
tampilan juga disertakan. Gambar di lokasi lain mungkin ditampilkan saat Anda mengerjakan tampilan, tetapi
tidak disertakan dalam berkas biner.

### Ukuran, pengulangan, dan posisi

Gambar ditempatkan seperti dalam CSS: pada ukuran aslinya dari kiri atas dan diulang. Karena itu, foto memerlukan `background-size`:

<!-- view: photo -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px",
  "background": "url(assets/photo.jpg)",
  "background-size": "cover",
  "background-repeat": "no-repeat",
  "background-position": "center"
} }
```

| Properti | Nilai |
| --- | --- |
| `background` | Warna, gradien, `url(file)`, atau lapisan-lapisannya |
| `background-color` | Warna, di bawah konten yang dimuat oleh `background` |
| `background-size` | `auto`, `cover`, `contain`, atau `100% 100%` |
| `background-repeat` | `repeat`, `no-repeat`, `repeat-x`, atau `repeat-y` |
| `background-position` | Kata kunci atau persentase, seperti `center`, `top left`, atau `50% 25%` |
| `overflow` | `hidden` atau `clip` mempertahankan elemen anak di dalam kotak bersudut bulat, seperti halnya `ClipContent`. Nilai default-nya adalah `visible` |

### Lapisan dan gradien

Lapisan dibaca seperti dalam CSS, dengan warna pada lapisan terakhir. Gambar berada di atas gradien:

<!-- view: layers -->
```json
{ "id": "layered", "type": "column", "style": {
  "height": "120px",
  "background": "url(assets/leaf.png), var(--w-surface) linear-gradient(90deg, #7c3aed88, #7c3aed00)"
} }
```

Sudut gradien menggunakan `deg`, `grad`, `rad`, atau `turn`, maupun `to right`, `to top left`, dan sebagainya. Posisi titik henti berupa persentase dari 0% hingga 100%. Gradien radial menerima `circle` atau `ellipse`, serta `at` dengan posisi. `conic-gradient`, `repeating-linear-gradient`, titik henti dalam piksel, dan ukuran seperti `closest-side` tidak digambar, dan view yang menggunakannya akan melaporkan hal tersebut.

### Token tema

Token tema dapat digunakan di mana pun warna dapat digunakan dan mengikuti perubahan tema, termasuk pada titik henti gradien, baik berasal dari baris daftar atau binding maupun dari file:

| Token | Warna |
| --- | --- |
| `--w-bg` | latar belakang halaman |
| `--w-surface` | latar belakang kartu atau panel |
| `--w-surface-2` | latar belakang panel yang lebih redup, yaitu latar belakang yang diredam |
| `--w-text` | teks |
| `--w-muted`, `--w-muted-foreground` | teks yang lebih redup, seperti yang digambar oleh properti `muted` milik teks |
| `--w-accent` | warna merek |
| `--w-border` | bingkai dan garis pemisah |
| `--w-danger` | kesalahan dan tindakan yang tidak dapat dibatalkan |

`--w-muted` adalah warna teks, sehingga latar belakang dengan warna tersebut tidak tampak berbeda dari teks di atasnya. Karena itu, gunakan `--w-surface-2`, seperti yang disarankan oleh `wails3 edit check`.

### Kartu dan file gambar

View mengikuti aturan yang sama pada `card`, `dialog`, atau `sheet`: `background` menggantikan isian, sedangkan bingkai, bayangan, dan sudut berasal dari skin kecuali `border`, `box-shadow`, atau `border-radius` menentukan lain. Untuk menggulir konten yang meluap, gunakan komponen `scroll`: `overflow` hanya memotong konten.

`url` menemukan filenya seperti `src` milik komponen gambar: di samping view atau di `assets/`. File tersebut dibundel ke dalam aplikasi dengan cara yang sama; `wails3 dev` yang sedang berjalan segera menampilkan perubahan saat file disimpan; dan file yang tidak ditemukan dilaporkan dengan kata-kata yang sama di `background`. Konten di bawah gambar yang hilang tetap digambar.

## Hal yang tidak dilakukan oleh latar belakang

- **Elemen anak tidak dipotong.** Elemen anak yang mencapai sudut membulat akan digambar di atasnya, kecuali elemen tersebut memiliki `ClipContent`.
- **Kontrol menerima warna.** Tombol, input, dan kontrol sejenis mengisi latar belakangnya sendiri. Karena itu, view akan melaporkan gradien atau gambar yang diterapkan pada kontrol tersebut dan meminta agar kontrol ditempatkan dalam container. Di Go, `Background` pada kontrol tersebut berada di bawah isian yang digambarnya.
- **Satu gambar per penggambaran.** Morph antara dua gambar memudarkan gambar pertama, menampilkan warna dan gradien di bawah keduanya pada titik tengah, lalu memunculkan gambar berikutnya secara bertahap. Snapshot morph yang disimpan mempertahankan ukuran penyesuaian dan posisi gambar, bukan pikselnya.
- **Jendela FluidUI menggambar semuanya.** Pada renderer CPU FluidUI, gradien digambar sepenuhnya, tetapi gambar hanya digambar sekali tanpa pengubinan.

Berikutnya: [Gerakan](/experimental/fluidui/motion/).
