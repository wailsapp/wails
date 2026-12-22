---
title: "Peristiwa dan tindakan"
description: "Tanggapi klik, perubahan, dan tombol keyboard, jalankan pekerjaan lambat di luar thread UI, serta laporkan kesalahan."
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

Ada dua cara untuk menanggapi pengguna. Handler seperti `OnClick` langsung berjalan di
thread UI. Tindakan yang diberikan kepada `Do` menunggu gilirannya dan berjalan di luar thread tersebut.

| | Berjalan di | Gunakan untuk |
| --- | --- | --- |
| `OnClick`, `OnChange`, `OnCommit` | thread UI | perubahan cepat: mengatur properti, membuka sesuatu |
| `Do`, `DoWith` | antrean tindakan jendela | pekerjaan yang mungkin memblokir: menyimpan berkas, memanggil layanan |

Thread UI menggambar jendela dan menangani input. Handler yang memblokir akan membuatnya tidak responsif.

## Handler

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick` menerima `func()`.
- `OnChange` berjalan setiap kali nilai berubah. Fungsi ini menerima `func(string)`, `func(bool)`, atau
  `func(float64)` sesuai dengan kontrolnya. Tab menerima `func(string)` dan akordeon menerima
  `func([]string)`. Fungsi bertipe lain menyebabkan panic pada sebagian besar kontrol.
- `OnCommit` berjalan saat pengeditan berakhir: ketika Enter ditekan pada bidang satu baris, atau ketika
  penggeser dilepas.
- Beberapa elemen memiliki handler sendiri, seperti `OnScroll`, `OnOpenChange`, dan
  `OnFileDrop`. Daftar memiliki `OnRow`. `OnFileDrop` dan `OnRow` berjalan di antrean tindakan.

Handler berjalan **sebelum** binding menulis nilai baru. Di `OnChange`, gunakan argumennya.
Properti yang terikat ke kontrol yang sama masih berisi nilai lama. Tindakan berjalan setelah
penulisan, sehingga membaca nilai baru.

## Tindakan

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

`Do` menjalankan fungsinya ketika kontrol digunakan: tombol diklik, Enter ditekan pada
bidang satu baris, penggeser dilepas, atau kotak centang, sakelar, pilihan, dan sejenisnya
diubah. Elemen yang tidak memiliki tindakan untuk dijalankan, seperti sebaris teks, merupakan kesalahan.

- Setiap jendela memiliki satu antrean. Tindakan berjalan satu per satu sesuai urutan terjadinya. Tindakan
yang lambat tidak membuat jendela tidak responsif, tetapi tindakan di belakangnya harus menunggu.
- Tindakan yang masih berjalan setelah 10 detik akan menampilkan toast "Masih bekerja". Tindakan tersebut tetap berlanjut.
- Ketika 256 tindakan sedang menunggu, tindakan baru akan ditolak.

Tindakan membaca nilainya ketika dijalankan, yang mungkin terjadi setelah pengguna mengetik sesuatu
yang lain. `DoWith` menerima nilai sebagaimana adanya saat tombol ditekan:

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## Kembali ke UI

Untuk mengubah apa yang tampil di layar dari suatu tindakan atau goroutine mana pun, atur sebuah properti.
Binding akan menangani sisanya.

Untuk sesuatu yang tidak dapat dinyatakan oleh properti, seperti memindahkan fokus, gunakan `Post`. Fungsi ini menjalankan
sebuah fungsi di thread UI dan dapat dipanggil dari goroutine mana pun:

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

`Post` mengembalikan `false` setelah jendela ditutup.

### Mengakses jendela dari kode Anda

`ui` adalah `*fluidui.UI` milik jendela. `window.WithView` memberikannya kepada Anda sebelum jendela
ditampilkan:

```go
var ui *fluidui.UI

content := window.Content(form, window.WithView(func(v *window.View) {
	ui = v.UI
}))
```

Setiap jendela memiliki miliknya sendiri, jadi gunakan variabel tersendiri untuk setiap jendela.

## Kesalahan

Kembalikan kesalahan dari suatu tindakan, lalu pengguna akan melihat toast berjudul "Tindakan gagal" dengan
teks kesalahan tersebut. Tindakan berikutnya tetap berjalan. Tindakan yang mengalami panic dilaporkan dengan cara yang sama.

Untuk menangani kegagalan sendiri, atur `OnActionError`, lalu kembalikan `true` untuk menyatakan bahwa Anda telah memberi tahu
pengguna. Kembalikan `false` agar toast tetap ditampilkan. Atur sebelum jendela ditampilkan:

```go
window.Content(form, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		status.Set("Could not save: " + failure.Err.Error())
		return true
	}
}))
```

Fungsi ini dapat berjalan di goroutine mana pun, jadi di dalamnya hanya atur properti atau gunakan `Post`. Fungsi ini juga menerima
laporan setelah 10 detik: `errors.Is(failure, fluidui.ErrActionStalled)` memberi tahu Anda jenis laporannya.

Handler seperti `OnClick` tidak mengembalikan apa pun. Tampilkan kegagalannya melalui properti.

Pekerjaan yang bukan tindakan, seperti goroutine buatan Anda sendiri, dapat melaporkan kesalahannya dengan cara yang sama
menggunakan `ReportError`, yang aman dipanggil dari goroutine mana pun. `ui` adalah UI jendela, dari
[Mengakses jendela dari kode Anda](#mengakses-jendela-dari-kode-anda):

```go
go func() {
	if err := syncNow(); err != nil {
		ui.ReportError("sync", err) // OnActionError hears it, or a toast shows it
	}
}()
```

## Pintasan keyboard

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

Binding tombol keyboard berjalan di goroutine-nya sendiri, bukan di thread UI. `Enqueue` memasukkan pekerjaan ke
antrean yang sama dengan `Do` dan harus dipanggil di thread UI, sehingga diperlukan `Post`. `app.KeyBinding`
dan akselerator menu juga dapat digunakan. Tombol yang sedang diketikkan ke dalam bidang akan dibiarkan ditangani oleh
bidang tersebut.

`UI.OnKey` menerima tombol keyboard di thread UI sebelum binding tombol keyboard milik jendela. Kembalikan `true`
setelah Anda menanganinya. Atur di `window.WithView`:

```go
v.UI.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyF5 {
		refresh.Set(true)
		return true
	}
	return false
}
```

Menu atau dialog yang terbuka menerima tombol lebih dahulu, begitu pula widget terfokus yang menanganinya.
Mengembalikan `true` untuk tombol seperti Enter atau Backspace mengambil tombol tersebut dari bidang yang terfokus.

## Peristiwa Wails

Jendela FluidUI tidak memerlukan peristiwa untuk mengubah apa yang ditampilkannya: properti melakukan itu. Peristiwa
Wails tetap tersedia untuk hal-hal yang terjadi di luar jendela, seperti pada aplikasi Wails lainnya.
`app.Event.On` menerima peristiwa khusus dari layanan, jendela lain, atau halaman web, dan
`OnWindowEvent` menerima peristiwa milik jendela itu sendiri, seperti fokus:

```go
status := fluidui.NewProperty("Waiting")

app.Event.On("sync-finished", func(e *application.CustomEvent) {
	status.Set("Synced")
})

w := app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title:   "events",
	Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(status) }),
})
w.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) {
	status.Set("Focused")
})
```

Callback berjalan di goroutine-nya sendiri, bukan di thread UI, jadi atur properti di dalamnya seperti
pada contoh ini, atau gunakan `Post`. Untuk memberi tahu pihak lain, panggil `app.Event.Emit("name", data)` dari tindakan atau
handler. Jendela web dalam aplikasi yang sama juga menerimanya: lihat
[Jendela Web dan FluidUI secara bersamaan](/experimental/fluidui/windows/#web-and-fluidui-windows-together).

## Pekerjaan panjang, progres, dan pembatalan

`fluidui.Job` menjalankan pekerjaan panjang sebagai tindakan yang dapat dibatalkan dan menampilkan sejauh mana progresnya.
`job.Run` membuat tindakan untuk `Do`. Pekerjaan Anda menerima `context.Context` yang diakhiri oleh `job.Cancel`,
serta fungsi yang mengatur `job.Progress` dari 0 hingga 1. `job.Running` bernilai true selama pekerjaan
berjalan. Ikat keduanya.

Tombol pembatalan harus menggunakan `OnClick`. Tindakan akan menunggu dalam antrean di belakang pekerjaan
yang seharusnya dihentikannya. Pekerjaan yang berhenti karena dibatalkan dengan mengembalikan kesalahan konteks
bukanlah kegagalan, sehingga toast tidak ditampilkan.

Program ini menyimulasikan ekspor berkas. Centang kotaknya terlebih dahulu untuk melihat kegagalan.

<!-- compile: events -->
```go
package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const failBox = "fail"

func main() {
	job := fluidui.NewJob()
	fail := fluidui.NewProperty(false)
	status := fluidui.NewProperty("Ready")
	idle := fluidui.Computed(job.Running, func(b bool) bool { return !b })

	export := job.Run(func(ctx context.Context, progress func(float64)) error {
		status.Set("Exporting")
		const steps = 20
		for step := 1; step <= steps; step++ {
			select {
			case <-ctx.Done():
				status.Set("Cancelled")
				return ctx.Err()
			case <-time.After(200 * time.Millisecond): // the slow part
			}
			if step == steps/2 && fail.Get() {
				status.Set("Failed")
				return errors.New("the disk is full")
			}
			progress(float64(step) / steps)
		}
		status.Set("Exported")
		return nil
	})

	exporter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(status).FontSize(24),
			fluidui.NewProgress(0).BindNumber(job.Progress).Fluid(),
			fluidui.FlexRow(
				fluidui.Button("Export").BindEnabled(idle).Do(export),
				fluidui.Button("Cancel").Variant(fluidui.Outline).BindEnabled(job.Running).
					OnClick(job.Cancel),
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

- Pekerjaan berjalan di luar thread UI, sehingga dapat menunggu dan jendela tetap responsif.
- `job.Running` mengaktifkan **Batalkan** selama pekerjaan berjalan, dan `idle` menonaktifkan **Ekspor**.
- Pekerjaan menunggu dengan `select`, sehingga langsung mendeteksi pembatalan alih-alih menunggu hingga setelah langkah berikutnya.
- Kesalahan yang dikembalikan menjadi toast. Pembatalan tidak.

Job adalah tindakan, sehingga tindakan jendela berikutnya menunggu selama job berjalan, dan setelah sepuluh detik
toast "Masih bekerja" akan menjelaskannya. Itulah sebabnya `idle` menonaktifkan **Ekspor**: penekanan kedua
akan menunggu dalam antrean dan mengekspor lagi setelah yang pertama selesai. Menutup jendela tidak
membatalkan pekerjaan: panggil `job.Cancel` saat jendela ditutup jika pekerjaan harus dihentikan.

Pekerjaan yang tidak boleh menahan tindakan lain dapat ditempatkan dalam goroutine buatan Anda sendiri, yang dimulai dari
`OnClick`. Laporkan kesalahannya menggunakan `ReportError` seperti di atas.

Berikutnya: [Daftar, formulir, dan data](/experimental/fluidui/notes-app/)
