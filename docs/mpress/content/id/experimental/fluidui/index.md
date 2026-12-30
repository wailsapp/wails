---
title: "FluidUI"
description: "Toolkit Go untuk antarmuka pengguna native di desktop dan ponsel, yang digambar menggunakan GPU tanpa HTML atau JavaScript."
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="Dasbor penjualan yang digambar oleh FluidUI dalam tema gelap: petak statistik, diagram garis, diagram donat, diagram batang, dan tabel pesanan terbaru" expand}

*Contoh `demo-dashboard`, digambar menggunakan GPU.*

@note{type="caution" title="Eksperimental"}
FluidUI adalah eksperimen yang harus diaktifkan secara eksplisit. FluidUI tetap nonaktif hingga Anda [mengaktifkannya](#aktifkan), dan API serta format filenya dapat berubah antar-rilis.

@end

FluidUI adalah toolkit untuk membangun antarmuka pengguna dengan Go. Anda mendeskripsikan jendela menggunakan fungsi Go, lalu FluidUI menggambarnya menggunakan GPU. Tidak ada HTML, JavaScript, maupun web view.

FluidUI merupakan bagian dari Wails v3. Jendela FluidUI adalah jendela Wails, sehingga menu, dialog, baki sistem, peristiwa, dan layanan berfungsi seperti pada aplikasi Wails lainnya. Gunakan FluidUI jika Anda ingin menulis seluruh aplikasi dengan Go.

## Program kecil

Ini adalah aplikasi lengkap: sebuah jendela dengan satu baris teks dan sebuah tombol.

```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	greeting := fluidui.NewProperty("Hello")
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello from Go")
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`greeting` adalah `Property`: nilai yang diikuti oleh jendela. Tekan tombol, properti akan berubah, dan teks ikut berubah.

## Yang Anda dapatkan

- **Komponen:** tombol, bidang, tabel, daftar, diagram, dialog, dan banyak lagi. Lihat [galeri komponen](/experimental/fluidui/components/).
- **Tema:** dua tampilan, masing-masing dengan mode terang dan gelap, serta warna pilihan Anda sendiri.
- **Gerakan:** animasi masuk, keluar, transisi, dan perubahan bentuk pada elemen apa pun.
- **Constructor:** [editor visual](/experimental/constructor/) opsional untuk layar yang ditulis sebagai file tampilan.
- **Agen:** agen AI dapat mengambil gambar aplikasi Anda dan menggunakannya saat Anda mengembangkan aplikasi.

FluidUI berjalan di macOS, Windows, dan Linux, serta di iOS dan Android, yang dukungannya [lebih baru daripada desktop](/experimental/fluidui/mobile/).

## Aktifkan

[Instal](/experimental/fluidui/install/) Go dan `wails3`. Membuat proyek dari templat FluidUI akan mengaktifkan FluidUI untuk proyek tersebut, sehingga tidak ada pengaturan lain yang diperlukan. Lihat [Aktifkan FluidUI](/experimental/fluidui/install/#turn-fluidui-on) untuk variabel lingkungannya.

## Buat aplikasi

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

Saat pertama kali dijalankan, proses ini menyelesaikan dependensi modul Go dan mengompilasi toolkit, sehingga memerlukan waktu satu atau dua menit. Setelah itu, sebuah jendela terbuka dan menanyakan siapa Anda. Ketik nama, lalu tekan **Sapa**.

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="Aplikasi awal: judul yang menanyakan siapa Anda, bidang nama, dan tombol Sapa" expand}

Proyek ini memiliki file-file berikut:

| File | Kegunaan |
| --- | --- |
| `main.go` | Seluruh aplikasi |
| `AGENTS.md` | Petunjuk bagi agen AI yang mengerjakan proyek |
| `wails.yaml`, `build/` | Cara aplikasi dibangun dan dikemas, serta gambar yang digunakannya |

Proyek ini juga memiliki repositori Git dan commit pertama. Tambahkan `--no-git` untuk tidak menyertakannya, atau `--look australis` untuk memulai dengan tampilan lainnya.

### Mulai dari tata letak

Tersedia juga templat dengan bilah samping, panel baki, wizard, dan bentuk umum lainnya. Lihat [Mulai dari tata letak](/experimental/fluidui/reference/#start-from-a-layout).

## Mulai dari mana

Baca halaman berikut secara berurutan.

**Mulai menggunakan**

1. [Instalasi](/experimental/fluidui/install/)
2. [Mulai cepat](/experimental/fluidui/first-app/)
3. [Tutorial: aplikasi catatan](/tutorials/05-notes-fluidui/)
4. [Cara kerja FluidUI](/experimental/fluidui/how-it-works/)

**Bangun antarmuka**

- [Tata letak](/experimental/fluidui/layout/)
- [State dan binding](/experimental/fluidui/state/)
- [Peristiwa dan tindakan](/experimental/fluidui/events/)
- [Daftar, formulir, dan data](/experimental/fluidui/notes-app/)
- [Layar dan navigasi](/experimental/fluidui/screens/)
- [Komponen Anda sendiri](/experimental/fluidui/components-in-go/)
- [Jendela](/experimental/fluidui/windows/)

**Tampilan dan nuansa**

- [Tema dan skin](/experimental/fluidui/themes/)
- [Latar belakang](/experimental/fluidui/backgrounds/)
- [Gerakan](/experimental/fluidui/motion/)

**Uji dan distribusikan**

- [Tangkapan layar dan agen AI](/experimental/fluidui/agents/)
- [Tutorial: membangun dengan agen AI](/experimental/fluidui/agent-tutorial/)
- [Bangun dan kemas](/experimental/fluidui/build/)
- [Ponsel dan tablet](/experimental/fluidui/mobile/)

**Referensi**

- [Galeri komponen](/experimental/fluidui/components/)
- [Komponen](/experimental/fluidui/reference/components/)
- [Perintah](/experimental/fluidui/reference/)
- [State setelah pembangunan ulang](/experimental/fluidui/rebuild-state/)
- [Batasan yang diketahui](/experimental/fluidui/what-to-expect/)

## Beri tahu kami apa yang Anda temukan

FluidUI adalah eksperimen, jadi kami ingin mendengar pengalaman Anda. Posting di [kategori Experiments pada GitHub Discussions](https://github.com/wailsapp/wails/discussions/categories/experiments). Jelaskan apa yang Anda coba, apa yang terjadi, dan platform yang Anda gunakan. Tangkapan layar akan membantu. Kami terutama ingin mengetahui bagian halaman ini yang tidak lagi berfungsi bagi Anda, serta apa yang ingin Anda bangun tetapi tidak dapat Anda buat.

Berikutnya: [Instalasi](/experimental/fluidui/install/).
