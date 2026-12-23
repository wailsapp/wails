---
title: "Daftar, formulir, dan data"
description: "Daftar rekaman, formulir untuk mengedit satu rekaman, serta penyimpanan di disk atau dalam basis data, diperagakan melalui aplikasi catatan dalam satu berkas Go."
slug: "experimental/fluidui/notes-app"
sourcePath: "experimental/fluidui/notes-app.md"
---

Panduan ini menunjukkan bagian-bagian yang dibutuhkan oleh sebagian besar aplikasi: daftar rekaman, formulir untuk mengedit satu rekaman, dan tempat untuk menyimpannya, baik di disk maupun dalam basis data. Panduan ini menggunakan satu aplikasi utuh, yaitu aplikasi catatan dalam satu berkas, lalu menjelaskan setiap bagiannya. Ganti seluruh isi `main.go` dengan aplikasi tersebut, lalu simpan.

Panduan ini mengasumsikan Anda telah memahami [State dan binding](/experimental/fluidui/state/) serta
[Event dan action](/experimental/fluidui/events/). Jika Anda lebih suka membuat aplikasi serupa secara
bertahap dengan penyimpanan SQLite, ikuti tutorial [Catatan di Go dengan FluidUI](/tutorials/05-notes-fluidui/).
Untuk membuat aplikasi catatan tanpa menulis kode Go, lihat
[Aplikasi catatan dari file data](/experimental/constructor/notes-app/).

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

`Note` menjalankan empat peran: sebagai baris dalam daftar, nilai formulir, argumen penyimpanan, dan data yang ditulis ke disk. Tidak ada bidang yang disalin dari satu bentuk data ke bentuk lainnya.

### Jendela dan status

`notes` adalah jendelanya, dan `window.Content` menerimanya karena sebuah fungsi yang mengembalikan `Element` sudah mencakup semua yang dibutuhkan jendela. `rows` menyimpan semua catatan. `current` menyimpan catatan yang sedang diedit, yaitu sebuah draf. Perubahannya diterapkan ke `rows` saat `save` dijalankan.

### Daftar

`fluidui.List` menampilkan `rows`, dengan satu `Element` per baris. Hanya baris yang terlihat yang dibuat, sehingga sepuluh ribu catatan hanya menggunakan sumber daya sebanyak catatan yang muat di layar. `Key` menentukan identitas sebuah baris. `Select` menyalin baris yang dipilih ke `current`, sehingga menekan sebuah baris akan mengisi formulir. Nilai dengan kunci yang tidak dimiliki baris mana pun berarti tidak ada yang dipilih. Dengan cara inilah **Catatan baru** memulai catatan yang belum ada dalam daftar, dan menghapus sebuah baris akan mengosongkan `current`.

### ID

Hanya elemen yang ditekan, diisi, atau dibaca oleh pengujian yang memiliki ID. ID tersebut berupa konstanta, sehingga salah ketik menyebabkan kompilasi gagal. Elemen lain tidak memerlukannya: jendela mengenali elemen lainnya berdasarkan posisinya, sedangkan baris dalam daftar dikenali berdasarkan posisinya di dalam baris.

### Bidang dan nilai turunan

`fluidui.FieldOf` menyajikan satu bidang dari `current` sebagai sesuatu yang dapat diikat oleh kontrol. Karena itu, mengetik di **Judul** akan mengubah `Title` tanpa mengubah `Body`. `fluidui.Computed` menghasilkan nilai turunan yang selalu diperbarui: dalam contoh ini, jumlah catatan serta pilihan antara formulir dan petunjuk yang akan ditampilkan.

### Formulir dan tindakannya

`fluidui.FormOf` adalah formulir untuk `current`. Cukup gunakan `Required`: tekan **Simpan** saat judul kosong, lalu bidang tersebut akan menjelaskan alasannya dan menerima fokus. Tombol terakhirnya dengan varian default akan mengirimkan formulir, seperti tombol Enter pada bidang satu baris, lalu `save` dijalankan dengan catatan sebagaimana nilainya pada saat itu. Tindakan dijalankan satu per satu, secara berurutan, dan di luar utas UI. Karena itu, `save` dan `remove` dapat membaca serta menetapkan `rows` tanpa kunci. `DoWith` dan `fluidui.With` memberikan perlakuan yang sama kepada **Hapus**.

### Menyimpan ke disk

`fluidui.Keep` memanggil `store` setelah setiap perubahan, di luar utas UI, sehingga antarmuka tidak pernah menunggu disk. Jika perubahan masuk saat penyimpanan sedang berlangsung, hanya perubahan terbaru yang ditulis. `store` menulis berkas baru lalu mengganti namanya, sehingga tidak ada data yang hilang jika penulisan gagal. Simpan data Anda di `os.UserConfigDir()`, bukan di samping aplikasi, karena aplikasi mungkin berada di lokasi yang tidak dapat ditulisi.

### Kesalahan

Tindakan atau `Keep` yang mengembalikan kesalahan akan menampilkannya dalam notifikasi toast, sehingga `store` hanya perlu menjelaskan apa yang salah. Perilaku default ini dapat diganti. `UI.OnActionError` menerima setiap kegagalan.

## Daftar rekaman

Daftar rekaman adalah `fluidui.Property` dari sebuah slice, fungsi yang membuat baris, dan `Key`. Ganti `main.go` dengan kode ini lalu jalankan. Daftar tersebut berisi dua catatan dengan judul yang sama:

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

### Mengapa baris memerlukan kunci

Tekan baris kedua dan **Flour and butter** akan muncul, karena `Key` menyatakan bahwa identitas sebuah baris adalah `ID` miliknya, apa pun yang ditampilkannya. Hal inilah yang membuat penyimpanan atau penghapusan baris terpilih aman. Kunci harus unik, tidak boleh kosong, dan tidak boleh berubah saat rekaman diedit. Karena itu, gunakan ID dan jangan pernah menggunakan judul. `Select` memerlukan `Key` dan tidak akan berjalan tanpanya.

### Memilih dan membuka baris

`Select` menyimpan salinan seluruh baris di `current`, dan salinan itulah yang diedit oleh formulir. `OnRow` dijalankan dalam antrean tindakan dengan baris yang dipilih, sehingga prosesnya boleh lambat, dan menerima baris sebagaimana nilainya pada saat itu.

### Tinggi daftar

Daftar memenuhi elemen induknya kecuali jika Anda menetapkan tingginya. Di dalam elemen yang dapat digulir, tidak ada tinggi yang dapat dipenuhi. Karena itu, tingginya mengikuti baris-barisnya hingga setinggi jendela, lalu daftar tersebut menggulir sendiri bagian yang tersisa.

## Menyimpannya dalam basis data

### Menentukan tabel

`pkg/data` menyimpan struct dalam SQLite menggunakan Go murni, sehingga tidak menambahkan pustaka C ke hasil build. Struct tersebut menjadi skema dan tidak ada SQL, sehingga formulir, baris, dan rekaman merupakan satu nilai yang sama:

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
store, err := data.Open[Note](db) // makes the table, or adds what is new
if err != nil {
	log.Fatal(err)
}
all, err := store.Rows(data.OrderBy("Title")) // a live list, loaded before the window opens
if err != nil {
	log.Fatal(err)
}
```

### Mengikatnya ke antarmuka

`all` diikat seperti `Ref` lainnya, sedangkan `store.Put` dan `store.Delete` adalah fungsi yang diterima formulir dan tindakan tanpa perantara. `fields` mewakili bidang-bidang formulir, seperti pada aplikasi lengkap di atas:

```go
fluidui.List(all, row).ID(noteList).Key(noteID).Select(current)
fluidui.FormOf(current, store.Put, fields...).ID(noteForm)
fluidui.Button("Delete").ID(deleteButton).DoWith(fluidui.With(current, store.Delete))
fluidui.Button("New note").ID(newButton).OnClick(func() { current.Set(Note{ID: data.NewID()}) })
```

Penulisan berjalan di luar utas UI, sebagaimana tindakan lainnya, dan daftar sudah mengikuti perubahan tersebut ketika tindakan selesai. Kegagalan menjadi kesalahan tindakan. Berikan ID kepada draf saat Anda membuatnya agar penyimpanan dua kali memperbarui satu rekaman yang sama.

### Dependensi dan penggantian nama

Jalankan `go mod tidy` setelah impor pertama; perintah tersebut menambahkan driver ke `go.mod`. Proyek yang tidak pernah mengimpor `pkg/data` tidak akan menyertakan SQLite. Untuk mengganti nama sebuah bidang, pertahankan ID-nya dengan tag yang menyimpan nama lama, seperti dalam ``Heading string `data:"Title"` ``, sehingga kolom dan nilai-nilainya tetap dipertahankan. Selebihnya tersedia di `go doc github.com/wailsapp/wails/v3/pkg/data`.

Berikutnya: [Layar dan navigasi](/experimental/fluidui/screens/).
