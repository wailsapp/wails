---
title: "Membuat aplikasi catatan"
description: "Aplikasi catatan dalam satu berkas Go: properti, tindakan, dan daftar, lalu rekaman dalam basis data."
slug: "experimental/fluidui/notes-app"
sourcePath: "experimental/fluidui/notes-app.md"
---

Ini adalah aplikasi lengkap dalam satu berkas: daftar catatan, formulir untuk mengedit salah satunya, dan JSON pada disk. Ganti seluruh isi `main.go` dengan kode ini, lalu simpan.

Versi yang lebih perlahan dan bertahap membangunnya bagian demi bagian, lalu menyimpannya dalam basis data.
Untuk mengikutinya, baca [Catatan dalam Go dengan FluidUI](/tutorials/05-notes-fluidui/). Untuk membuat
aplikasi catatan tanpa menulis kode Go, lihat [Aplikasi catatan dari file data](/experimental/constructor/notes-app/).

## Aplikasi lengkap

<!-- compile: notes -->
```go
// Command notes is a notes application in one file: a list of structs, a form on a
// struct, and JSON kept under the user's config directory.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

func noteID(n Note) string { return n.ID }

// The IDs of what a test presses, types into and reads. Nothing else needs one: a
// window names the rest by their place.
const (
	newButton    = "new"
	noteList     = "notes"
	noteCount    = "count"
	hint         = "nothing"
	noteForm     = "note"
	titleField   = "title"
	titleInput   = "title-input"
	bodyInput    = "body-input"
	saveButton   = "save"
	deleteButton = "delete"
)

func load(file string) ([]Note, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var notes []Note
	return notes, json.Unmarshal(data, &notes)
}

// store replaces the file in one step, so a failed write loses nothing.
func store(file string, notes []Note) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(notes, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(file+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(file+".tmp", file)
}

// notes is the window. It reads the notes first, so a file it cannot read stops here.
func notes() fluidui.Element {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	file := filepath.Join(dir, "wails-notes", "notes.json")
	stored, err := load(file)
	if err != nil {
		log.Fatal(err)
	}
	rows := fluidui.NewProperty(stored)
	current := fluidui.NewProperty(Note{})
	fluidui.Keep(rows, func(all []Note) error { return store(file, all) })

	save := func(n Note) error {
		all := rows.Get()
		if i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID }); i >= 0 {
			all[i] = n
		} else {
			all = append(all, n)
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(rows.Get(), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}
	row := func(n Note) fluidui.Element {
		return fluidui.FlexColumn(fluidui.Text(n.Title).Weight(600), fluidui.Text(n.Body).FontSize(12)).Gap(2)
	}
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").ID(newButton).OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, row).ID(noteList).Key(noteID).Select(current).Grow(1),
			fluidui.Text("").ID(noteCount).BindText(count).FontSize(12),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").ID(hint).BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().ID(titleInput).BindValue(title)).ID(titleField).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().ID(bodyInput).BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save").ID(saveButton),
				fluidui.Button("Delete").ID(deleteButton).Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).ID(noteForm).BindVisible(editing).Grow(1).Padding(24),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/notes-light.webp" dark="/assets/fluidui/notes-dark.webp" alt="Aplikasi catatan dengan tiga catatan: Groceries dipilih dalam daftar, sedangkan judul dan isi catatannya terbuka untuk diedit dengan tombol Save dan Delete" expand}

## Cara kerja aplikasi catatan

### Satu tipe untuk semuanya

`Note` menjalankan empat fungsi: sebagai baris daftar, nilai formulir, argumen penyimpanan, dan data yang ditulis ke disk. Tidak ada penyalinan bidang dari satu bentuk ke bentuk lain.

### Jendela dan status

`notes` adalah jendelanya, dan `window.Content` menerimanya karena jendela hanya memerlukan fungsi yang mengembalikan `Element`. `rows` menyimpan semua catatan. `current` menyimpan catatan yang sedang diedit, yaitu sebuah draf. Perubahannya diterapkan ke `rows` saat `save` dijalankan.

### Daftar

`fluidui.List` menampilkan `rows`, dengan satu `Element` per baris. Hanya baris yang terlihat yang ada, sehingga sepuluh ribu catatan menggunakan sumber daya sebanyak catatan yang memenuhi satu layar. `Key` menentukan pengenal baris. `Select` menyalin baris yang dipilih ke `current`, sehingga menekan baris akan mengisi formulir. Nilai dengan kunci yang tidak dimiliki baris mana pun tidak memilih apa pun. Dengan cara inilah **Catatan baru** memulai catatan yang belum ada dalam daftar, dan menghapus baris akan mengosongkan `current`.

### ID

Hanya elemen yang ditekan, diketikkan, atau dibaca oleh pengujian yang memiliki ID, dan ID tersebut berupa konstanta sehingga kesalahan ketik menyebabkan kompilasi gagal. Elemen lain tidak memerlukannya: jendela mengenali elemen lainnya berdasarkan posisinya, dan baris daftar berdasarkan posisinya di dalam baris.

### Bidang dan nilai turunan

`fluidui.FieldOf` menyajikan satu bidang dari `current` sebagai sesuatu yang dapat diikat oleh kontrol. Karena itu, mengetik di **Judul** akan mengubah `Title` tanpa mengubah `Body`. `fluidui.Computed` menurunkan sebuah nilai dan menjaganya tetap mutakhir: dalam contoh ini, jumlah catatan serta apakah formulir atau petunjuk yang ditampilkan.

### Formulir dan tindakannya

`fluidui.FormOf` adalah formulir untuk `current`. Cukup gunakan `Required`: tekan **Simpan** saat judul kosong, lalu bidang tersebut akan menjelaskan alasannya dan menerima fokus. Tombol terakhirnya dengan varian default akan mengirimkan formulir, sebagaimana tombol Enter dalam bidang satu baris, lalu `save` dijalankan dengan catatan sebagaimana keadaannya saat itu. Tindakan dijalankan satu per satu, secara berurutan dan di luar thread UI, sehingga `save` dan `remove` dapat membaca serta menetapkan `rows` tanpa kunci. `DoWith` dan `fluidui.With` memperlakukan **Hapus** dengan cara yang sama.

### Menyimpan ke disk

`fluidui.Keep` memanggil `store` setelah setiap perubahan, di luar thread UI, sehingga antarmuka tidak pernah menunggu disk. Jika perubahan tiba saat proses penyimpanan berlangsung, hanya perubahan terbaru yang ditulis. `store` menulis berkas baru lalu mengganti namanya, sehingga kegagalan penulisan tidak menghilangkan apa pun. Simpan data di `os.UserConfigDir()`, bukan di samping aplikasi, karena aplikasi mungkin berada di lokasi yang tidak dapat ditulisi.

### Kesalahan

Tindakan atau `Keep` yang mengembalikan kesalahan akan menampilkannya dalam toast, sehingga `store` hanya perlu menjelaskan apa yang salah. Perilaku default ini dapat diganti. `UI.OnActionError` menerima setiap kegagalan.

## Daftar rekaman

Daftar rekaman adalah `fluidui.Property` dari sebuah slice, fungsi yang membuat baris, dan `Key`. Ganti `main.go` dengan kode berikut lalu jalankan. Kode ini memiliki dua catatan dengan judul yang sama:

<!-- compile: rows -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type Note struct {
	ID, Title, Body string
}

func main() {
	notes := fluidui.NewProperty([]Note{
		{"1", "Shopping list", "Milk and eggs"},
		{"2", "Shopping list", "Flour and butter"},
	})
	current, opened := fluidui.NewProperty(Note{}), fluidui.NewProperty("Nothing opened yet")
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	records := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.List(notes, func(n Note) fluidui.Element { return fluidui.Text(n.Title) }).
				Key(func(n Note) string { return n.ID }).
				Select(current).
				OnRow(func(n Note) error {
					opened.Set("Opened note " + n.ID)
					return nil
				}).Height(fluidui.Px(120)),
			fluidui.Input().BindValue(body).Fluid(),
			fluidui.Text("").BindText(opened).Muted(),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "Records",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Records", Width: 420, Height: 300,
		Content: window.Content(records),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/rows-light.webp" dark="/assets/fluidui/rows-dark.webp" alt="Dua rekaman dengan judul yang sama, rekaman kedua dipilih, dan bidang di bawahnya menampilkan isi serta catatan mana yang dibuka" expand}

### Alasan baris memerlukan kunci

Tekan baris kedua dan **Tepung dan mentega** akan muncul, karena `Key` menyatakan bahwa identitas sebuah baris adalah `ID`-nya, apa pun yang ditampilkannya. Inilah yang membuat penyimpanan atau penghapusan baris terpilih aman. Kunci harus unik, tidak boleh kosong, dan tidak boleh berubah saat rekaman diedit. Karena itu, gunakan ID dan jangan pernah menggunakan judul. `Select` memerlukan `Key` dan tidak akan dimulai tanpanya.

### Memilih dan membuka baris

`Select` menyimpan salinan seluruh baris dalam `current`, dan salinan inilah yang diedit oleh formulir. `OnRow` dijalankan pada antrean tindakan dengan baris yang dipilih, sehingga prosesnya boleh lambat, dan menerima baris sebagaimana keadaannya saat itu.

### Tinggi daftar

Daftar memenuhi elemen induknya kecuali Anda memberinya tinggi. Di dalam sesuatu yang dapat digulir, tidak ada tinggi yang dapat dipenuhi. Karena itu, daftar akan setinggi baris-barisnya hingga mencapai tinggi jendela, lalu menggulir sendiri sisanya.

## Menggulir kembali ke atas

Area gulir mempertahankan posisi offset saat kontennya berubah, sehingga halaman yang menampilkan item lain akan dimulai dari posisi terakhir item sebelumnya. Panggil `UI.ScrollTo` saat pengguna melakukan navigasi, dengan `0, 0` untuk posisi teratas. `ui` adalah `*fluidui.UI` milik jendela, yaitu bidang `UI` dari `window.View` miliknya:

```go
const pageArea = "page" // the ID given to the page's fluidui.ScrollArea

nav := fluidui.NewNav("notes") // the name of the page to start on, not an ID
nav.Watch(func(string) {
	ui.Post(func() { _ = ui.ScrollTo(pageArea, 0, 0) })
})
```

`ScrollToSmooth` menerima argumen yang sama, tetapi bergerak secara halus menuju posisi tersebut. Keduanya membatasi offset sesuai konten dan mengembalikan kesalahan untuk ID yang bukan area gulir.

## Menyimpannya dalam basis data

### Menentukan tabel

`pkg/data` menyimpan struct dalam SQLite menggunakan Go murni, sehingga tidak menambahkan pustaka C ke build. Struct tersebut merupakan skema dan tidak ada SQL, sehingga formulir, baris, dan rekaman merupakan satu nilai:

```go
type Note struct {
	ID    string
	Title string
	Body  string
}

db, err := data.OpenApp("notes") // data.db in the user's config folder
if err != nil {
	log.Fatal(err)
}
notes, err := data.Open[Note](db) // makes the table, or adds what is new
if err != nil {
	log.Fatal(err)
}
all, err := notes.Rows(data.OrderBy("Title")) // a live list, loaded before the window opens
if err != nil {
	log.Fatal(err)
}
```

### Mengikatnya ke antarmuka

`all` diikat seperti `Ref` lainnya, sedangkan `notes.Put` dan `notes.Delete` adalah fungsi yang diterima formulir dan tindakan, tanpa perantara:

```go
fluidui.List(all, row).ID(noteList).Key(noteID).Select(current)
fluidui.FormOf(current, notes.Put, fields...).ID(noteForm)
fluidui.Button("Delete").ID(deleteButton).DoWith(fluidui.With(current, notes.Delete))
fluidui.Button("New note").ID(newButton).OnClick(func() { current.Set(Note{ID: data.NewID()}) })
```

Penulisan berjalan di luar thread UI, seperti tindakan lainnya, dan daftar sudah mengikuti perubahannya saat tindakan berakhir. Kegagalan menjadi kesalahan tindakan tersebut. Berikan ID kepada draf saat Anda membuatnya, sehingga menyimpan dua kali akan memperbarui satu rekaman.

### Dependensi dan penggantian nama

Jalankan `go mod tidy` setelah impor pertama, yang menambahkan driver ke `go.mod`. Proyek yang tidak pernah mengimpor `pkg/data` tidak akan memuat SQLite. Untuk mengganti nama bidang, pertahankan ID-nya dengan tag yang menyimpan nama lama, seperti pada ``Heading string `data:"Title"` ``, sehingga kolom beserta nilainya tetap ada. Selebihnya tersedia di `go doc github.com/wailsapp/wails/v3/pkg/data`.

Berikutnya: [Jendela](/experimental/fluidui/windows/).
