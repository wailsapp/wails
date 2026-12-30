---
title: "Catatan di Go dengan FluidUI"
description: "Tulis aplikasi catatan secara manual dalam satu file Go, dirender oleh GPU, disimpan di SQLite, tanpa frontend web"
slug: "tutorials/05-notes-fluidui"
sourcePath: "tutorials/05-notes-fluidui.md"
---

Dalam tutorial ini, Anda akan menulis aplikasi catatan dalam satu file Go. Tidak ada HTML, JavaScript, maupun tampilan web: GPU menggambar setiap widget, dan kode Go Anda menjadi seluruh antarmukanya.

![Aplikasi catatan yang sudah selesai](/assets/tutorials/notes-fluidui/finished.png)

@note{type="caution" title="Eksperimental"}
FluidUI adalah eksperimen yang harus diaktifkan secara khusus. [Aktifkan fitur ini](/experimental/fluidui/#turn-it-on) sebelum mengikuti tutorial ini.

@end

@note{type="tip"}
Untuk aplikasi serupa yang dibuat dalam satu langkah dan menyimpan data ke file JSON, lihat [Daftar, formulir, dan data](/experimental/fluidui/notes-app/). Untuk membuatnya tanpa menulis kode Go, lihat [Aplikasi catatan dari file data](/experimental/constructor/notes-app/).

@end

## Yang akan Anda buat

- Daftar catatan di sebelah kiri dan formulir untuk mengedit catatan di sebelah kanan
- Buat baru, simpan, dan hapus
- Penyimpanan di SQLite, tanpa SQL
- Aplikasi terpaket yang dapat Anda serahkan kepada orang lain
- Aplikasi yang sama di iOS dan Android

## Yang akan Anda pelajari

- Mengapa satu struct sudah cukup untuk baris, formulir, dan rekaman yang disimpan
- Cara properti menghubungkan state dengan widget
- Cara action menjauhkan pekerjaan lambat dari antarmuka
- Cara aplikasi Wails disusun: `application.New`, window dari `app.Window`, dan `app.Run`
- Cara satu tata letak menyesuaikan diri dengan jendela dan ponsel
- Cara melihat aplikasi Anda dari terminal, seperti yang dilakukan agen

## Instal FluidUI

Anda memerlukan [Go 1.26](https://go.dev/dl/) atau versi yang lebih baru serta Git, kemudian komponen yang diperlukan sistem Anda. Instal `wails3`. Pembuatan proyek dari templat FluidUI pada langkah berikutnya akan mengaktifkan FluidUI untuk proyek tersebut, sebagaimana dijelaskan dalam [Aktifkan fitur ini](/experimental/fluidui/#turn-it-on):

@tabs{sync-key="platform"}
[macOS]
Anda juga memerlukan Xcode Command Line Tools, yang tersedia dari `xcode-select --install`.

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Windows]
Di PowerShell:

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Linux]
Anda juga memerlukan compiler C serta paket pengembangan GTK 4 dan WebKitGTK 6.0. Di Ubuntu atau Debian: `sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`.

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

@end

Jika `wails3` mencetak sesuatu yang tidak semestinya, `wails3` versi lama mungkin berada sebelum versi baru di `PATH` Anda. `which -a wails3` (`where.exe wails3` di PowerShell) menampilkan setiap salinan sesuai urutan percobaannya.

@note{type="tip" title="Di mesin virtual tanpa GPU"}
Di Windows atau Linux, jalankan `export WAILS_FLUIDUI_SOFTWARE=1` di setiap terminal yang Anda gunakan; jika tidak, aplikasi akan berhenti dan memberi tahu alasannya. Di PowerShell, perintahnya adalah `$env:WAILS_FLUIDUI_SOFTWARE = "1"`.

@end

## Buat aplikasi

@steps
### Buat proyek

Minta templat Go berdasarkan namanya. Tanpa `-t`, `wails3 init` akan membuat frontend web.

```bash
wails3 init -n notes -t fluid-starter
cd notes
wails3 dev
```

Pada kali pertama, proses ini menyiapkan renderer dan mengompilasi toolkit sehingga memerlukan satu atau dua menit. Setelah itu, sebuah window terbuka dan menanyakan siapa Anda. Ketik nama, lalu tekan **Sapa**.

![Aplikasi awal](/assets/tutorials/notes-fluidui/hello.png)

Biarkan `wails3 dev` tetap berjalan. Setiap kali Anda menyimpan file `.go`, perintah tersebut akan membangun ulang dan memulai ulang aplikasi. Jika kode Anda tidak dapat dikompilasi, galat akan muncul di terminal dan aplikasi tetap terbuka sampai Anda memperbaikinya.

Buka `main.go`. Satu file tersebut adalah seluruh aplikasi.

### Tampilkan daftar catatan

Ganti seluruh isi `main.go` dengan kode berikut, lalu simpan:

<!-- compile: list -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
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

![Tiga catatan dalam daftar](/assets/tutorials/notes-fluidui/list.png)

Mulailah dari `main` karena bagian ini sama di setiap aplikasi Wails. `application.New` membuat aplikasi yang memiliki segala sesuatu selain konten jendela: nama, menu, dialog, layanan, dan event-nya. `app.Window` adalah sumber pembuatan jendela, dan `NewFluidUIWindow` meminta satu jendela dengan judul dan ukuran tertentu. `app.Run` memulai aplikasi dan menjalankannya hingga aplikasi berhenti; di macOS, fungsi ini tidak pernah mengembalikan kontrol. Di macOS, aplikasi tetap berjalan ketika jendela terakhirnya ditutup kecuali aplikasi meminta sebaliknya, dan baris `Mac` menyatakan permintaan tersebut. Di Windows dan Linux, aplikasi berhenti dengan sendirinya.

`window.Content` adalah tampilan yang ditunjukkan oleh window. Fungsi ini menerima fungsi Anda, yang berjalan sebelum frame pertama dan mengembalikan seluruh isi window.

`fluidui.Property` adalah state dan aman digunakan dari goroutine mana pun. Setiap widget merupakan `Element`: sebuah constructor yang diikuti modifier berantai. Tata letaknya menggunakan flexbox, sehingga `FlexRow` menempatkan elemen turunannya berdampingan dan `Grow(1)` memberikan sisa tinggi kepada daftar.

`fluidui.List` menggambar satu `Element` untuk setiap catatan. Hanya baris yang terlihat yang dibuat, sehingga biaya untuk sepuluh ribu catatan sama dengan biaya untuk sejumlah catatan yang memenuhi layar. `Key` menentukan identitas sebuah baris. Karena itu, dua catatan dapat memiliki judul "Belanja" yang sama dan tetap menjadi dua catatan terpisah.

### Edit catatan dalam formulir

Ganti kembali `main.go`. Kode ini menambahkan `current`, yaitu catatan yang sedang diedit, beserta formulir untuk catatan tersebut:

<!-- compile: form -->
```go
package main

import (
	"log"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(fluidui.Button("Save")),
		).Grow(1).Padding(24),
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

Tekan baris "Belanja" kedua. Formulir akan menampilkan "Roti". Ubah isinya, lalu tekan **Simpan**; baris tersebut akan ikut diperbarui. Kosongkan judul, lalu tekan **Simpan**; kolom tersebut akan menjelaskan mengapa penyimpanan tidak dapat dilakukan.

![Catatan yang terbuka dalam formulir](/assets/tutorials/notes-fluidui/form.png)

`Select` menyalin baris yang dipilih ke `current`. `current` adalah draf: teks yang Anda ketik akan mengubahnya, sedangkan daftar tidak berubah hingga `save` dijalankan.

`fluidui.FieldOf` menyajikan satu field struct sebagai sesuatu yang dapat diikat oleh control. Dengan demikian, pengetikan di **Judul** akan mengubah `Title` tanpa memengaruhi `Body`. `BindValue` menghubungkan control secara dua arah.

`fluidui.FormOf` adalah formulir untuk `current`. Validasi hanya memerlukan `Required`. Tombol default terakhir pada formulir akan mengirimkan formulir, sebagaimana tombol Enter pada field satu baris, dan `save` menerima catatan dalam keadaannya pada saat itu.

### Tambah baru dan hapus

Ganti `main.go` sekali lagi:

<!-- compile: actions -->
```go
package main

import (
	"log"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(slices.Clone(rows.Get()), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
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

Tekan **Catatan baru**, isi formulirnya, lalu simpan. Setelah itu, pilih catatan tersebut dan tekan **Hapus**.

![Aplikasi tanpa item yang dipilih](/assets/tutorials/notes-fluidui/actions.png)

`fluidui.Computed` menghasilkan suatu nilai dan terus memperbaruinya. Di sini, nilai tersebut menentukan apakah Anda melihat formulir atau petunjuk. Catatan baru langsung memperoleh ID, tetapi belum masuk ke daftar karena nilai dengan key yang tidak dimiliki baris mana pun berarti tidak memilih apa pun. Menghapus baris yang dipilih akan mengosongkan `current` sehingga petunjuk ditampilkan kembali.

Action berjalan satu per satu secara berurutan dan di luar thread UI. Karena itu, `save` dan `remove` dapat membaca serta menetapkan `rows` tanpa lock, dan keduanya dapat berjalan selama apa pun. `DoWith` dan `fluidui.With` memberikan catatan kepada **Hapus** dalam keadaan saat Anda menekan tombol.

Jika sebuah action mengembalikan galat, aplikasi akan menampilkannya dalam toast.

### Simpan catatan dalam database

Tutup aplikasi dan catatan Anda akan hilang. Perbaiki hal tersebut dengan mengganti `main.go` dengan kode berikut:

<!-- compile: data -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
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

`pkg/data` adalah import baru, sehingga `go.mod` memerlukan drivernya. Di terminal kedua dalam folder yang sama, jalankan perintah berikut satu kali:

```bash
go mod tidy
```

`wails3 dev` mendeteksi perubahan pada `go.mod` dan membangun ulang aplikasi. Pada proyek yang dibuat dengan `wails3` versi lama, perintah tersebut hanya memantau file Go, jadi simpan kembali `main.go`. Aplikasi dimulai dengan daftar kosong. Tambahkan catatan, tutup window, lalu jalankan aplikasi kembali; catatan tersebut masih tersimpan.

Bandingkan ini dengan langkah sebelumnya. `save` dan `remove` sudah tidak ada, begitu pula data contoh. Struct tersebut menjadi skema: `data.Open` membuat tabel atau menambahkan bagian yang baru, tanpa SQL. `store.Rows` adalah daftar aktif yang diikat seperti properti lainnya, sehingga daftar tersebut mengikuti setiap operasi tulis. `store.Put` dan `store.Delete` memiliki bentuk yang diterima oleh `FormOf` dan `With`, sehingga dapat langsung digunakan.

`data.OpenApp("notes")` menyimpan `data.db` di folder konfigurasi pengguna Anda, bukan di sebelah aplikasi yang mungkin berada di lokasi yang tidak dapat ditulisi. Ini adalah SQLite dalam Go murni, sehingga tidak menambahkan pustaka C ke build, dan proyek yang tidak pernah mengimpor `pkg/data` tidak akan menyertakannya.

### Ubah tampilannya

Hanya ada satu set widget. Skin mengubah tampilan dan gerakannya, tetapi tidak pernah mengubah fungsinya. Tampilan merupakan milik konten, bukan jendela, sehingga menjadi opsi `window.Content`. Tambahkan `"github.com/wailsapp/wails/v3/pkg/fluidui/skins"` ke impor Anda, lalu ganti `main` dengan ini:

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" }
	}`))
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes, window.Theme(brand)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Semua kontrol ikut berubah karena tema mengubah widget yang sama, bukan menggantinya. Token yang salah eja akan dilaporkan beserta nama-nama yang dapat Anda gunakan. Jendela mengikuti tampilan terang atau gelap sistem Anda.

### Buka jendela kedua

Jendela kedua dibuat dengan pemanggilan kedua. Jendela ini menampilkan jumlah catatan dari daftar aktif yang sama, sehingga jumlahnya mengikuti setiap penyimpanan. Database dipindahkan ke `main` agar dapat digunakan bersama oleh kedua jendela, dan `OnShutdown` menutupnya. Di macOS, `app.Run` tidak kembali saat aplikasi berhenti, sehingga `defer` di dalam `main` mungkin tidak pernah dijalankan. Operasi penyimpanan yang sedang berlangsung telah selesai ketika `OnShutdown` dijalankan. Ganti `main.go` dengan ini:

<!-- compile: windows -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
	)
}

func stats(rows fluidui.Ref[[]Note]) fluidui.Element {
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	return fluidui.Text("").BindText(count).FontSize(24).Weight(600).Padding(24)
}

func main() {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name:       "Notes",
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: func() { db.Close() },
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(func() fluidui.Element { return notes(store, rows) }),
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Name: "stats", Title: "Stats", Width: 260, Height: 120,
		Content: window.Content(func() fluidui.Element { return stats(rows) }),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Kedua jendela terbuka di tengah layar, dengan jendela yang terakhir dibuat berada paling atas, jadi geser Stats ke samping. Simpan catatan di satu jendela dan jumlahnya akan berubah di jendela lainnya. Setiap jendela memiliki widgetnya sendiri, sedangkan nilai yang diikat pada keduanya tetap merupakan satu nilai.

`NewFluidUIWindow` dapat digunakan kapan saja, sehingga `Do` milik sebuah tombol juga dapat membuka jendela. Sebagai pengganti `Width` dan `Height`, jendela kecil seperti ini dapat menetapkan `SizeToContent: true`, lalu terbuka dengan ukuran yang sesuai dengan kontennya. `Width` yang Anda berikan tetap, sedangkan tingginya dihitung, sehingga teks dari `fluidui.Text` atau `fluidui.NewTypography` terbungkus pada lebar tersebut, kecuali jika `.Truncate()` mempertahankannya dalam satu baris. Nilai yang dikembalikan adalah jendela Wails, sehingga `SetTitle`, `Close`, dan API jendela lainnya tersedia, serta `app.Window.GetByName("stats")` dapat menemukannya. Nama opsinya sama seperti pada jendela web, misalnya `MinWidth`, `X`, `Frameless`, dan `Mac`. Jendela web juga dapat berada dalam aplikasi yang sama di samping jendela-jendela ini dengan `app.Window.NewWithOptions`.

Ini adalah aplikasi Wails biasa, sehingga seluruh fitur Wails lainnya juga tersedia. Menu ditempatkan di `app.Menu.Set`, dengan `UseApplicationMenu: true` pada jendela yang menampilkannya di Windows dan Linux. Layanan ditempatkan di `application.Options`, dan peristiwa diteruskan melalui `app.Event`, sama seperti dalam tutorial lainnya ini.

### Periksa dari terminal

Hentikan `wails3 dev` dengan Ctrl+C. Agen memeriksa hasil kerjanya dengan cara ini, dan Anda pun dapat melakukannya:

```bash
wails3 shot --out notes.png
wails3 shot --dark --width 800 --height 600 --out dark.png
```

`wails3 shot` membangun dan menjalankan proyek, menggambar jendela pertamanya di dalam jendela yang berada di luar layar, lalu berhenti. Kesalahan build dikembalikan sebagai teks. `go doc` adalah referensinya dan mencakup setiap widget:

```bash
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/data Store
```

`AGENTS.md` milik proyek mengajarkan hal yang sama kepada agen, sehingga Anda dapat memintanya melakukan perubahan, misalnya "tambahkan jumlah kata di bawah catatan". Agar agen juga dapat mengendalikan aplikasi yang sedang berjalan, jalankan aplikasi dengan sebuah alamat:

@tabs{sync-key="platform"}
[macOS]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
Di PowerShell:

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

Ini menyediakan [MCP](https://modelcontextprotocol.io) di `http://127.0.0.1:8765/mcp`, dengan alat untuk mencantumkan setiap widget, mengeklik, mengetik, mengambil tangkapan layar, dan membaca apa yang terjadi. Layanan ini nonaktif kecuali Anda menetapkan alamat tersebut, dan aplikasi yang sudah dibangun sama sekali tidak dapat menyediakannya.

### Jalankan di ponsel

File yang sama berjalan di iOS dan Android. Ada dua perbedaan pada ponsel: layarnya sempit, dan ponsel hanya menampilkan jendela pertama aplikasi, sehingga Stats tidak muncul.

Lebar daftar adalah 280 piksel dan formulir menggunakan ruang yang tersisa. Akibatnya, di ponsel hampir tidak ada ruang untuk formulir. Sebagai gantinya, izinkan baris membungkus. `Basis` adalah lebar yang diinginkan suatu bagian, `Grow` adalah bagiannya dari ruang yang tersisa, dan `Wrap` memindahkan bagian yang tidak muat ke baris tersendiri. Di jendela yang lebar, daftar dan formulir tetap berdampingan seperti sebelumnya, sedangkan di ponsel daftar berada di atas formulir. Ganti fungsi `notes` dengan ini:

<!-- compile: phone -->
```go
func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Basis(fluidui.Px(280)).Grow(1).Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Basis(fluidui.Px(320)).Grow(2).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Basis(fluidui.Px(320)).Grow(2).Padding(24),
	).Wrap()
}
```

Ada empat perubahan: `.Width(fluidui.Px(280)).NoShrink()` pada daftar sekarang menjadi `.Basis(fluidui.Px(280)).Grow(1)`, teks dan formulir menggunakan `.Basis(fluidui.Px(320)).Grow(2)` sebagai pengganti `.Grow(1)`, dan baris diakhiri dengan `.Wrap()`. Jalankan `wails3 dev` lalu persempit jendela; formulir akan berpindah ke bawah daftar.

Untuk memasangnya di ponsel, instal komponen yang tercantum di [Ponsel dan tablet](/experimental/fluidui/mobile/#what-you-need): Xcode di Mac untuk iPhone, serta Android SDK beserta NDK-nya untuk Android. Kemudian, dari proyek:

```bash
# The iOS Simulator
wails3 run --target ios/arm64
# The Android Emulator on a Mac with Apple silicon, or an Android phone (not yet tried)
wails3 run --target android/arm64
# The Android Emulator on a Linux or Windows PC, or an Intel Mac
wails3 run --target android/amd64
```

Setiap perintah membangun aplikasi, menginstalnya, lalu menjalankannya. Catatan disimpan di ponsel, dalam penyimpanan milik aplikasi itu sendiri.

Android Emulator di PC menjalankan Android x86_64, yang menghentikan aplikasi jika aplikasi tersebut melakukan beberapa panggilan sistem lama yang dipertahankan x86_64 sebelum panggilan yang lebih baru tersedia; SQLite yang digunakan oleh `data` melakukan panggilan tersebut. Hingga masalah ini diperbaiki di upstream, arahkan proyek ke salinan yang telah ditambal sebelum menjalankan `android/amd64`:

```bash
go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1
go mod tidy
```

Ponsel, serta emulator di Mac dengan Apple silicon, menjalankan Android arm64 dan tidak memerlukan semua ini.

@video{src="/assets/videos/notes-phones-av1.mp4, /assets/videos/notes-phones-h264.mp4" poster="/assets/videos/notes-phones-poster.webp" title="Aplikasi catatan di iOS Simulator dan Android Emulator: dua catatan ditambahkan dan dibuka, lalu salah satunya dihapus" width="1248" height="1320"}

@image{light="/assets/tutorials/notes-fluidui/phones-light.webp" dark="/assets/tutorials/notes-fluidui/phones-dark.webp" alt="Aplikasi catatan di iOS Simulator dan Android Emulator, dengan dua catatan dalam daftar di atas formulir yang menampilkan catatan pertama"}

Di iPhone, ketuk bagian layar yang kosong untuk menyembunyikan papan ketik; papan ketik Android memiliki tombol untuk melakukannya. `wails3 shot` dan alamat MCP hanya tersedia untuk desktop; build untuk ponsel tidak memiliki keduanya.

### Bangun dan serahkan aplikasinya

```bash
wails3 build
wails3 package
```

`wails3 build` menempatkan aplikasi di `bin/`, dan aplikasi tersebut tidak memerlukan berkas lain. `wails3 package` menambahkan hasil yang Anda serahkan kepada orang lain: `.dmg` di macOS; penginstal di Windows yang tidak memerlukan perangkat lunak lain untuk diinstal; serta paket `.deb`, `.rpm`, Arch, dan AppImage di Linux. Semuanya berada di `bin/`. Perintah ini membuat hasil yang dicantumkan oleh `wails.yaml` di bawah `formats` dan melewati hasil yang tidak dapat dibuat oleh komputer ini, beserta alasannya.

Buka aplikasi yang telah dipaketkan dari pengelola berkas Anda, tambahkan catatan, tutup aplikasi, lalu buka kembali.

@end

## Jika terjadi masalah

| Yang Anda lihat | Artinya |
| --- | --- |
| `invalid remote git URL` dari `wails3 init` | `wails3` Anda tidak mengenali `fluid-starter`, sehingga merupakan salinan versi lama. Periksa `wails3 version` |
| `wails3` menampilkan bantuannya dan tidak melakukan apa pun | Ini adalah salinan versi lama yang sama, yang tidak mengenali perintah tersebut |
| `no required module provides package` atau `missing go.sum entry` untuk `pkg/data` | Jalankan `go mod tidy` di dalam proyek. Baris `go get` yang disarankan Go bukan yang Anda perlukan di sini |
| Aplikasi langsung terbuka lalu tertutup di Android Emulator, dan log-nya menampilkan `hardware GPU required` | Emulator melakukan rendering menggunakan perangkat lunak. Jalankan dengan GPU komputer Anda: `emulator -avd <name> -gpu host` |
| `requires an Android NDK` dari `wails3 run` | Instal NDK seperti yang ditunjukkan di [Ponsel dan tablet](/experimental/fluidui/mobile/#android-tools), lalu atur `ANDROID_HOME` |
| Aplikasi menolak untuk dimulai dan menyebutkan rendering | Komputer ini tidak memiliki GPU yang dapat digunakan oleh toolkit. Di Windows atau Linux, tetapkan `WAILS_FLUIDUI_SOFTWARE=1` untuk menjalankannya sekali; macOS memerlukan GPU |

## Langkah selanjutnya

- [Cara kerja FluidUI](/experimental/fluidui/how-it-works/) menjelaskan konsep-konsep yang digunakan dalam tutorial ini, sedangkan panduan-panduan setelahnya membahas setiap konsep tersebut secara lebih mendalam
- Jalankan `wails3 docs` untuk membuka situs web dokumentasi di browser Anda
- [Panduan Windows](/experimental/fluidui/windows/) membahas menu, dialog, dan baki sistem, yang sama seperti pada aplikasi Wails lainnya
- Constructor, editor visualnya, membangun widget yang sama dengan seret dan lepas: jalankan `wails3 constructor`
- [Beri tahu kami apa yang Anda temukan](https://github.com/wailsapp/wails/discussions/categories/experiments), termasuk bagian mana pun dalam tutorial ini yang membuat Anda harus menebak
