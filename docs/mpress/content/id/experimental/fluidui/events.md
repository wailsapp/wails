---
title: "Peristiwa dan tindakan"
description: "Tanggapi klik, perubahan, dan tombol, jalankan pekerjaan lambat di luar thread UI, serta laporkan kesalahan."
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

Ada dua cara untuk menanggapi pengguna. Handler seperti `OnClick` langsung berjalan di thread UI. Tindakan yang diberikan kepada `Do` menunggu gilirannya dan berjalan di luar thread tersebut.

| | Berjalan di | Gunakan untuk |
| --- | --- | --- |
| `OnClick`, `OnChange`, `OnCommit` | thread UI | perubahan cepat: mengatur properti, membuka sesuatu |
| `Do`, `DoWith` | antrean tindakan jendela | pekerjaan yang mungkin memblokir: menyimpan file, memanggil layanan |

Thread UI menggambar jendela dan menangani input. Handler yang memblokir akan membuatnya tidak responsif.

## Handler

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick` menerima `func()`.
- `OnChange` berjalan setiap kali nilai berubah. Fungsi ini menerima `func(string)`, `func(bool)`, atau `func(float64)` sesuai dengan kontrolnya. Tab menerima `func(string)` dan akordeon menerima `func([]string)`. Fungsi dengan tipe lain menyebabkan panic pada sebagian besar kontrol.
- `OnCommit` berjalan ketika pengeditan berakhir: saat Enter ditekan dalam kolom satu baris atau penggeser dilepaskan.
- Beberapa elemen memiliki handler tersendiri, seperti `OnScroll`, `OnOpenChange`, dan `OnFileDrop`. Daftar memiliki `OnRow`. `OnFileDrop` dan `OnRow` berjalan dalam antrean tindakan.

Handler berjalan **sebelum** binding menulis nilai baru. Di `OnChange`, gunakan argumennya. Properti yang terikat ke kontrol yang sama masih menyimpan nilai lama. Tindakan berjalan setelah penulisan, sehingga membaca nilai baru.

## Tindakan

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

`Do` menjalankan fungsinya ketika kontrol digunakan: tombol diklik, Enter ditekan dalam kolom satu baris, penggeser dilepaskan, atau kotak centang, sakelar, pilihan, dan sejenisnya diubah. Elemen yang tidak memiliki sesuatu untuk ditindaklanjuti, seperti sebaris teks, akan menimbulkan kesalahan.

- Setiap jendela memiliki satu antrean. Tindakan berjalan satu per satu sesuai urutan terjadinya. Tindakan yang lambat tidak membuat jendela tidak responsif, tetapi tindakan di belakangnya harus menunggu.
- Tindakan yang masih berjalan setelah 10 detik akan menampilkan toast "Masih bekerja". Tindakan tersebut tetap berlanjut.
- Ketika 256 tindakan sedang menunggu, tindakan baru akan ditolak.

Tindakan membaca nilainya saat dijalankan, yang mungkin terjadi setelah pengguna mengetik sesuatu yang lain. `DoWith` menerima nilai sebagaimana adanya ketika tombol ditekan:

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## Kembali ke UI

Untuk mengubah apa yang tampil di layar dari suatu tindakan atau goroutine mana pun, atur properti. Binding akan menangani sisanya.

Untuk sesuatu yang tidak dapat dinyatakan oleh properti, seperti memindahkan fokus, gunakan `Post`. Fungsi ini menjalankan suatu fungsi di thread UI dan dapat dipanggil dari goroutine mana pun:

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

`Post` mengembalikan `false` setelah jendela ditutup.

### Mengakses jendela dari kode Anda

`ui` adalah `*fluidui.UI` milik jendela. `window.WithView` memberikannya kepada Anda sebelum jendela ditampilkan:

```go
var ui *fluidui.UI

content := window.Content(form, window.WithView(func(v *window.View) {
	ui = v.UI
}))
```

Setiap jendela memilikinya sendiri, jadi berikan variabel tersendiri untuk setiap jendela.

## Kesalahan

Kembalikan kesalahan dari suatu tindakan, dan pengguna akan melihat toast berjudul "Tindakan tersebut gagal" beserta teks kesalahannya. Tindakan berikutnya tetap berjalan. Tindakan yang mengalami panic dilaporkan dengan cara yang sama.

Untuk menangani kegagalan sendiri, atur `OnActionError` dan kembalikan `true` untuk menunjukkan bahwa Anda telah memberi tahu pengguna. Kembalikan `false` untuk tetap menampilkan toast. Atur sebelum jendela ditampilkan:

```go
window.Content(form, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		status.Set("Could not save: " + failure.Err.Error())
		return true
	}
}))
```

Fungsi tersebut dapat berjalan di goroutine mana pun, jadi di dalamnya hanya atur properti atau `Post`. Fungsi tersebut juga menerima laporan setelah 10 detik: `errors.Is(failure, fluidui.ErrActionStalled)` memberi tahu Anda laporan mana yang diterima.

Handler seperti `OnClick` tidak mengembalikan apa pun. Tampilkan kegagalannya melalui properti.

## Pintasan papan ketik

Untuk pintasan yang menjalankan kode Anda sendiri, tambahkan `KeyBindings` ke opsi jendela:

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "form", Width: 420, Height: 220,
	Content: content,
	KeyBindings: map[string]func(application.Window){
		"CmdOrCtrl+S": func(application.Window) {
			ui.Post(func() {
				ui.Enqueue(fluidui.Action{Name: "save", Run: save})
			})
		},
	},
})
```

Key binding berjalan di goroutine tersendiri, bukan di thread UI. `Enqueue` memasukkan pekerjaan ke antrean yang sama dengan `Do` dan harus dipanggil di thread UI; karena itu diperlukan `Post`. `app.KeyBinding` dan akselerator menu juga dapat digunakan. Tombol yang sedang diketikkan ke dalam kolom akan diserahkan kepada kolom tersebut.

`UI.OnKey` menerima tombol di thread UI sebelum key binding jendela. Kembalikan `true` setelah Anda menanganinya. Atur dalam `window.WithView`:

```go
v.UI.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyF5 {
		refresh.Set(true)
		return true
	}
	return false
}
```

Menu atau dialog yang terbuka menerima tombol terlebih dahulu, demikian pula widget berfokus yang menanganinya. Mengembalikan `true` untuk tombol seperti Enter atau Backspace akan mengambil tombol tersebut dari kolom yang berfokus.

## Pekerjaan panjang, progres, dan pembatalan

Atur properti dari tindakan selagi berjalan, lalu ikat properti tersebut. Tidak tersedia pembatalan bawaan: periksa sebuah flag atau batalkan `context.Context` dari kode Anda sendiri. Tombol pembatalan harus menggunakan `OnClick`. Jika menggunakan tindakan, tindakan tersebut akan menunggu dalam antrean di belakang pekerjaan yang hendak dihentikannya.

Program ini menyimulasikan ekspor file. Centang kotaknya terlebih dahulu untuk melihat proses tersebut gagal.

<!-- compile: events -->
```go
package main

import (
	"errors"
	"log"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const failBox = "fail"

func main() {
	busy, fail := fluidui.NewProperty(false), fluidui.NewProperty(false)
	done := fluidui.NewProperty(0.0)
	status := fluidui.NewProperty("Ready")
	idle := fluidui.Computed(busy, func(b bool) bool { return !b })
	var stop atomic.Bool

	export := func() error {
		stop.Store(false)
		busy.Set(true)
		defer busy.Set(false)
		done.Set(0)
		status.Set("Exporting")

		const steps = 20
		for step := 1; step <= steps; step++ {
			if stop.Load() {
				status.Set("Cancelled")
				return nil
			}
			time.Sleep(200 * time.Millisecond) // the slow part
			if step == steps/2 && fail.Get() {
				status.Set("Failed")
				return errors.New("the disk is full")
			}
			done.Set(float64(step) / steps)
		}
		status.Set("Exported")
		return nil
	}

	exporter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(status).FontSize(24),
			fluidui.NewProgress(0).BindNumber(done).Fluid(),
			fluidui.FlexRow(
				fluidui.Button("Export").BindEnabled(idle).Do(export),
				fluidui.Button("Cancel").Variant(fluidui.Outline).BindEnabled(busy).
					OnClick(func() { stop.Store(true) }),
			).Gap(8),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(failBox).BindChecked(fail),
				fluidui.NewLabel("Make it fail").For(failBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "export",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "export", Width: 420, Height: 260,
		Content: window.Content(exporter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- `export` berjalan di luar thread UI sehingga dapat melakukan sleep, sementara jendela tetap responsif.
- `busy` menonaktifkan **Ekspor** saat berjalan dan mengaktifkan **Batalkan**.
- `stop` adalah `atomic.Bool` karena digunakan oleh dua goroutine.
- Kesalahan yang dikembalikan menjadi toast.

Pekerjaan yang tidak boleh menghambat tindakan lain dapat ditempatkan dalam goroutine Anda sendiri yang dimulai dari `OnClick`. Anda sendiri kemudian harus menampilkan kesalahannya: FluidUI hanya melaporkan kesalahan dari tindakan.

Berikutnya: [Daftar, formulir, dan data](/experimental/fluidui/notes-app/)
