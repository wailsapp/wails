---
title: "Hubungkan tampilan ke Go"
description: "Ikat tampilan ke properti dan tindakan Go, dengan formulir, daftar, dan data yang dimuat saat aplikasi dimulai; gabungkan Go dan tampilan; lalu tinggalkan JSON."
slug: "experimental/constructor/go"
sourcePath: "experimental/constructor/go.md"
---

Tampilan tidak pernah berisi logika. Tampilan menyebutkan status dan tindakan Go, lalu Wails menghubungkannya.

@image{light="/assets/constructor/events-light.webp" dark="/assets/constructor/events-dark.webp" alt="Properties tombol Save: label, varian, dan pengikatannya, serta peristiwa Click yang memanggil preferences.save" expand}

## Tambahkan properti dan tindakan

Tambahkan penghitung ke `views/preferences.go`. Ada dua bidang baru dalam struct dan satu metode baru di bawahnya:

```go
type Preferences struct {
	Name       fluidui.Property[string]
	Updates    fluidui.Property[bool]
	Appearance fluidui.Property[string]
	Status     fluidui.Property[string]
	Count      fluidui.Property[string]
	taps       int
}

// Tap counts presses of the Tap button.
func (p *Preferences) Tap() error {
	p.taps++
	p.Count.Set(fmt.Sprintf("Tapped %d times", p.taps))
	return nil
}
```

Bidang yang diekspor dapat diikat oleh tampilan, sedangkan bidang yang tidak diekspor menjadi milik Anda. `Get()` pada properti membacanya dan `Set()` mengubahnya, lalu tampilan mengikuti perubahan tersebut. Simpan; proses yang berjalan akan membuat ulang pengikatan, membangun ulang, dan memulai ulang.

### Gunakan nama baru dalam tampilan

Nama baru kini tersedia dan juga ditawarkan oleh Constructor. Tambahkan kedua simpul ini ke daftar `children` halaman dalam tampilan Anda, setelah tombol Save:

```json
{
  "id": "tap",
  "type": "button",
  "props": { "label": "Tap" },
  "events": { "click": "preferences.tap" }
},
{
  "id": "count",
  "type": "text",
  "props": { "text": "" },
  "bindings": { "text": { "source": "preferences.count", "mode": "oneWay" } }
}
```

`preferences.tap` berarti metode `Tap` milik tipe `Preferences`, sedangkan `preferences.count` berarti bidang `Count` miliknya. Perubahan pada Go-lah yang memerlukan kompilasi. Perubahan tampilan setelahnya tidak memerlukannya.

## Formulir, daftar, dan data

### Formulir

Formulir memerlukan satu tindakan. Letakkan bidang dan tombol dalam `form`, lalu hubungkan peristiwa `submit` miliknya:

```json
{
  "id": "note",
  "type": "form",
  "props": { "reset": true },
  "events": { "submit": "notes.save" },
  "children": [
    {
      "id": "title",
      "type": "input",
      "props": { "label": "Title", "required": true },
      "bindings": {
        "value": { "source": "notes.title", "mode": "twoWay" },
        "error": { "source": "notes.titleError", "mode": "oneWay" }
      }
    },
    { "id": "save", "type": "button", "props": { "label": "Save" } }
  ]
}
```

`submit` dipicu saat Enter ditekan dalam bidang satu baris dan dari tombol utama terakhir pada formulir. Aturan seperti `required`, `pattern`, `minlength`, dan `inputType` dijalankan ketika pengguna meninggalkan bidang dan saat formulir dikirim: bidang yang gagal akan menampilkan alasannya dan tindakan tidak dijalankan. Atur properti yang diikat ke `error` dari tindakan untuk menampilkan pesan Anda sendiri pada suatu bidang. `reset` mengosongkan formulir setelah pengiriman berhasil. `AGENTS.md` pada setiap proyek memuat daftar lengkapnya.

### Daftar

Daftar rekaman adalah `fluidui.List` dari [Daftar rekaman](/experimental/fluidui/notes-app/#lists-of-records), yang ditulis sebagai tampilan. Buat daftar tersebut di Constructor, dalam proyek dari templat **Kosong** atau templat lainnya:

1. Tambahkan **List** dari Library, klik kanan, lalu pilih **Ikat baris (rekaman)…**.
2. Ketik nama seperti `notes` lalu tekan Enter. `views/home.go` memperoleh properti berisi baris dan struct untuk baris tersebut jika belum ada:

   ```go
   type Home struct {
   	Message fluidui.Property[string]
   	Notes   fluidui.Property[[]Note]
   }

   // Note is one record. ID identifies it, so keep it unique and unchanging: a list
   // follows its rows, and finds the chosen one, by this and never by what they say.
   type Note struct {
   	ID    string
   	Title string
   }
   ```

   Nama struct berasal dari nama properti. Jika proyek sudah memiliki struct, popover juga menawarkan **Baris baru dari** untuk setiap struct. Daftar dihubungkan pada langkah yang sama: `id` menjadi kunci barisnya, sedangkan Row dengan Text yang menampilkan `{row.title}` menjadi baris yang diulanginya. Satu kali Undo akan menghapus semuanya, termasuk Go, kecuali Anda sudah mengubah struct tersebut. Kanvas dan Preview menampilkan tiga baris contoh, dan baris pertama adalah baris yang dapat diedit.
3. Klik kanan daftar, pilih **Ikat yang dipilih (rekaman terpilih)…**, lalu tekan Enter. Tindakan ini menambahkan `Selected fluidui.Property[Note]`, dan nilai baris yang dipilih disimpan di sana.
4. Tambahkan bidang ke `Note`, lalu bidang itu ditawarkan di setiap tempat yang dapat menggunakannya. Klik kanan kontrol dalam baris dan pilih **Tampilkan bidang baris…** untuk `{row.title}` tanpa perlu mengetiknya, atau gunakan **Bidang baris** di Inspector. Klik kanan Input di tempat lain, lalu **Ikat nilai…** menawarkan `home.selected.title`, yang mengedit bidang tersebut pada rekaman terpilih.
5. **Saat diklik…** pada daftar membuat tindakan yang menerima baris tersebut: `func (h *Home)
   Opened(row Note) error`. Tombol dalam baris juga dapat melakukannya; dengan cara inilah baris memperoleh tombol Delete.

#### Pilih kunci baris

**Kunci baris** di Inspector merupakan pilihan di antara bidang-bidang struct. Constructor memilih `id`, kemudian `uuid` atau `guid`, lalu bidang milik struct itu sendiri seperti `noteID`, kemudian bidang yang berakhiran `ID`, lalu `key` atau `slug`. Jika tidak ada satu pun, Constructor tidak memilih apa pun dan memberitahukannya; Constructor tidak akan menggunakan judul karena hal itu akan membuat dua catatan dengan judul yang sama menjadi satu baris.

#### Daftar dalam file tampilan

Daftar yang sama dalam file tampilan:

```json
{
  "id": "notes",
  "type": "list",
  "props": { "rowKey": "id" },
  "bindings": {
    "rows": { "source": "home.notes", "mode": "oneWay" },
    "selected": { "source": "home.selected", "mode": "twoWay" }
  },
  "events": { "click": "home.opened" },
  "children": [
    {
      "id": "row",
      "type": "row",
      "children": [{ "id": "title", "type": "text", "props": { "text": "{row.title}" } }]
    }
  ]
}
```

- Satu elemen anak tersebut adalah barisnya. Untuk menempatkan lebih dari satu kontrol di dalamnya, gunakan `row` atau `card`.
- `{row.title}` dalam teks mana pun miliknya adalah `Title` dari baris tersebut, sedangkan `ID` adalah `{row.id}`. Baris dibuat dari nilainya sehingga memiliki semua ini dan tidak memiliki `bindings`. Aplikasi akan menyebutkan bidang yang tidak dimiliki struct ketika memuat tampilan. `wails3 edit check` tidak dapat melihat struct sehingga hanya memperingatkan jika tidak ada baris contoh yang memiliki bidang tersebut.
- Baris memilih tampilannya dengan cara yang sama: `"variant": "{row.tone}"` pada badge, atau `"background": "{row.colour}"` dalam `style` miliknya. Nilai yang tidak dapat diterima komponen akan menampilkan nilai bawaannya dan dilaporkan satu kali. Di luar baris, ikat `variant` atau `style.background` ke properti string sebagai gantinya.
- `rows` bersifat satu arah, sedangkan `selected` memerlukan `rowKey`. Bidang `selected` yang berupa `string`, `bool`, `float64`, atau `[]string` dapat diikat berdasarkan nama, seperti `home.selected.title`.
- Tindakan yang menerima struct akan diberi baris, baik dari `click` milik daftar maupun dari kontrol dalam baris. Di tempat lain, sebutkan sumber nilainya dengan `"with": { "click": "home.selected" }`.

#### Daftar teks biasa

Daftar yang hanya berisi teks tetap dapat berupa `fluidui.Property[[]string]`, dengan `items` untuk baris, `value` untuk `fluidui.Property[string]` yang menyimpan baris terpilih, dan **Selectable** diaktifkan. Constructor mengaktifkan Selectable ketika Anda mengikat `value`. `items` dalam `props` adalah baris contoh untuk kanvas, sedangkan aplikasi menampilkan properti sebagai gantinya:

```json
{
  "id": "tags",
  "type": "list",
  "props": { "selectable": true, "items": ["Home", "Work"] },
  "bindings": {
    "items": { "source": "home.tags", "mode": "oneWay" },
    "value": { "source": "home.tag", "mode": "twoWay" }
  }
}
```

Baris teks hanya dikenali berdasarkan teksnya, tanpa hal lain. Dua baris dengan teks yang sama menjadi satu pilihan: `value` menyimpan teks tersebut sehingga tidak ada cara untuk mengetahui baris mana yang ditekan, dan keduanya ditandai untuk menunjukkannya. Jangan gunakan bentuk ini untuk sesuatu yang dapat disimpan atau dihapus oleh pengguna. Jika dua baris cocok, `wails3 edit check` memperingatkan tentang baris contoh; ketika baris berasal dari Go, proses pengembangan mencetak peringatan ke terminal dan Console.

Mengatur `value` dari Go memindahkan tanda, sebagaimana ketika mengatur `selected`, dan mengosongkannya akan membatalkan semua pilihan.

### Muat data saat aplikasi dimulai

Klik kanan halaman, lalu pilih **Saat dimuat…**. Tindakan ini menambahkan metode kosong ke tipe tampilan Anda:

```go
// Load is an action home.view.json can call.
func (h *Home) Load() error {
	return nil
}
```

Isi metode tersebut dengan hal yang perlu dimuat, misalnya
`h.Notes.Set([]Note{{ID: "1", Title: "First note"}})`.

Metode ini berjalan satu kali, di luar thread UI, ketika tampilan pertama kali dibuka. Penyimpanan yang memuat ulang tampilan tidak menjalankannya lagi; begitu pula jendela yang ditutup lalu dibuka kembali. Anda juga dapat melakukannya dalam `main.go` sebelum `LoadView`, seperti cara Settings memanggil `preferences.Open()`.

Simpan data Anda di `os.UserConfigDir()`, bukan di samping aplikasi yang mungkin berada di lokasi yang tidak dapat ditulisi. `views/preferences.go` dalam Settings melakukan hal ini.

## Gabungkan Go dan tampilan

### Letakkan Go di dalam tampilan

Tampilan dapat memuat Go. Tambahkan metode yang mengembalikan `fluidui.Element` ke tipe tampilan:

```go
// Stamp is Go inside the view.
func (h *Home) Stamp() fluidui.Element {
	return fluidui.Button("Drawn by Go").Do(func() error {
		h.Message.Set("Pressed in Go")
		return nil
	})
}
```

Tambahkan **Elemen Go** dari Library, lalu pilih `home.stamp` untuk **Slot** di Inspector. Constructor tidak menjalankan Go Anda sehingga kanvas dan Preview menampilkan placeholder bertuliskan `Go element · home.stamp`, sedangkan aplikasi yang berjalan menampilkan tombol tersebut. Dalam file tampilan, elemen ini berupa satu simpul:

```json
{ "id": "stamp", "type": "go-element", "props": { "slot": "home.stamp" } }
```

`views.Register` menghubungkan metode tersebut untuk Anda. Untuk fungsi yang tidak berada pada tipe tampilan, panggil `bindings.Slot("home.stamp", build)` sebelum `LoadView`.

### Letakkan tampilan di dalam Go

Go juga dapat memuat tampilan. `Element` menempatkan tampilan yang telah dimuat ke dalam pohon yang Anda buat; tampilan tersebut menggunakan skin dari elemen di sekitarnya, sedangkan pengikatan dan tindakannya berfungsi seperti dalam jendela:

```go
home := &views.Home{}
bindings := view.NewBindings()
views.Register(bindings, home)
page, err := view.LoadView(views.Files, "home.view.json", bindings)
if err != nil {
	log.Fatal(err)
}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 760, Height: 640,
	Content: window.Content(func() fluidui.Element {
		return fluidui.FlexRow(
			fluidui.Button("From Go").Do(func() error {
				home.Message.Set("Set by the Go around it")
				return nil
			}),
			page.Element("home"),
		).Gap(12).Padding(12)
	}),
})
```

## Konversikan tampilan menjadi Go (eject)

Ketika sebuah layar sudah terlalu kompleks untuk ditangani oleh view-nya, tulis layar tersebut sebagai Go, satu kali:

```sh
wails3 edit eject --view home.view.json
```

Tindakan tersebut menulis `views/home_view.go` dengan `func HomeView(home *Home) fluidui.Element` dalam bentuk konstruktor yang biasanya Anda tulis sendiri. Daftar baris dihasilkan sebagai `fluidui.List` beserta `Key`, `Select`, dan `OnRow` miliknya. File tersebut sepenuhnya milik Anda: tidak ada header yang dihasilkan dan tidak ada yang membacanya kembali, sehingga konversi ini hanya berlangsung satu arah, dan eject tidak akan menimpanya. Tampilkan dari `main.go`:

```go
home := &views.Home{}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 560, Height: 620,
	Content: window.Content(func() fluidui.Element { return views.HomeView(home) }),
})
```

### Yang tidak ikut dikonversi

Eject mencetak apa saja yang tidak ikut dikonversi, dan setiap item tersebut menjadi `TODO` dalam kode. Teks terikat adalah kasus yang umum: view menampilkan teksnya sendiri hingga properti memiliki nilai, sedangkan Go menampilkan properti tersebut, jadi tetapkan nilainya dari Go. Constructor tidak memiliki tombol untuk ini, jadi jalankan perintahnya di terminal.

Berikutnya: [Aplikasi catatan dari file data](/experimental/constructor/notes-app/).
