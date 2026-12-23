---
title: "Aplikasi catatan dari file data"
description: "Buat aplikasi catatan dari tampilan dan file data, tanpa menulis kode Go sendiri."
slug: "experimental/constructor/notes-app"
sourcePath: "experimental/constructor/notes-app.md"
---

Semua yang dibahas sejauh ini berawal dari Go. Yang satu ini tidak. Empat perintah menghasilkan aplikasi catatan yang menyimpan tulisan Anda:

@image{light="/assets/constructor/notes-design-light.webp" dark="/assets/constructor/notes-design-dark.webp" alt="Contoh Notes di Constructor: daftar, editor, dan bilah status pada kanvas, masing-masing terhubung ke properti atau tindakannya" expand}

```sh
wails3 init -n notes -t views-blank
cd notes
wails3 edit data new note --fields 'title!,body:text,done:bool'
wails3 edit data scaffold note --view home --replace
wails3 dev
```

## Yang Anda dapatkan

Anda mendapatkan daftar catatan di samping formulir, dengan New, Save, dan Delete. Catatan disimpan di `data.db` dalam folder aplikasi di bawah `os.UserConfigDir()`, dan tetap tersedia saat aplikasi dimulai kembali.
Objek pertama menjalankan `go mod tidy` karena objek itulah yang memasukkan basis data ke dalam proyek. Proyek tanpa file data tidak menyertakan SQLite.

## Membuat objek data

`wails3 edit data new` menulis `views/data/note.data.json`, yang menjadi sumber kebenaran untuk sebuah catatan. File ini berupa JSON biasa, dengan satu objek dalam satu file dan urutan yang selalu sama:

```json
{
  "version": 1,
  "name": "Note",
  "table": "note",
  "fields": [
    { "id": "id", "name": "ID", "type": "string", "key": true },
    { "id": "title", "name": "Title", "type": "string", "required": true },
    { "id": "body", "name": "Body", "type": "text" },
    { "id": "done", "name": "Done", "type": "bool" }
  ]
}
```

## Menghasilkan struct Go

Dari sana, `wails3 edit sync` menulis `views/note_gen.go`, sebuah struct seperti yang akan Anda tulis sendiri, dan struct inilah yang didistribusikan:

```go
type Note struct {
	ID    string `data:"id,key"`
	Title string `data:"title"`
	Body  string `data:"body"`
	Done  bool   `data:"done"`
}
```

## Membuat kerangka tampilan

`wails3 edit data scaffold` menulis tampilan biasa, jadi ubahlah seperti tampilan lainnya. Node `data-source`, seperti `TDataSource` milik Delphi, menghubungkannya. Node ini tidak menggambar apa pun:

```json
{ "id": "data", "type": "data-source", "props": { "object": "note", "name": "notes" } }
```

### Nama yang disediakan sumber data

Daftar dan formulir mengikat data yang disediakannya, menggunakan nama yang juga akan dimiliki model buatan Anda sendiri:

| Nama | Fungsinya |
| --- | --- |
| `notes.rows` | `rows` milik daftar |
| `notes.current` | `selected` milik daftar, serta catatan yang diedit formulir |
| `notes.current.title` | Salah satu field-nya |
| `notes.new` | Memulai catatan baru |
| `notes.save` | Menyimpan `notes.current`. Berikan ke `submit` milik formulir atau `click` milik tombol |
| `notes.delete` | Menghapus `notes.current` |
| `notes.remove` | Menghapus baris tempat ini digunakan |

Tambahkan `"order": "-title"` untuk mengurutkan, dengan koma di antara field, dan `"limit": 50` untuk lima puluh baris pertama. Dua tampilan dengan node yang sama berbagi baris yang sama.

## Mengubah objek saat aplikasi berjalan

Ubah objek saat aplikasi sedang berjalan:

```sh
wails3 edit data add-field note mood
wails3 edit data scaffold note --view home --replace
```

Field tersebut muncul di jendela yang sedang berjalan dalam waktu kurang dari satu detik tanpa mengompilasi apa pun, sementara `wails3 dev` membangun ulang di belakangnya. Sampai proses itu selesai, jendela berjalan menggunakan tipe yang dibuat dari file, dan log menyatakannya. Setiap perintah mencetak apakah aplikasi yang sedang berjalan dapat menampilkan perubahan tersebut beserta alasannya, sebagai `rebuild` dan `why`. Objek pertama menyatakan bahwa build diperlukan karena aplikasi belum memiliki basis data.

### Mengganti nama field

Untuk mengganti nama field:

```sh
wails3 edit data rename-field note title heading
```

ID tetap sama, sehingga kolom beserta nilainya tetap ada, dan file data mengingat nama lama. Tampilan yang menggunakannya ikut berubah, tetapi hanya pada bagian yang menyebut nama field tersebut: label kontrol, seperti **Title** di atas input, adalah teks yang dapat Anda sesuaikan. Tampilan yang memuat daftar hal lain selain catatan diserahkan kepada Anda karena `{row.title}` tidak menunjukkan daftar mana yang dimaksud, dan perintah tersebut menyatakannya.

`wails3 edit sync` membaca kode Go Anda untuk menemukan nama field di `data.Where`, `data.OrderBy`, `data.Condition`, dan `data.Query`; nama lama akan menghentikan build dengan menyebutkan nama field tersebut sekarang. Kepastian hanya dapat diberikan untuk kueri yang dapat dikaitkan dengan suatu store: kueri yang dibuat di tempat lain hanya dilaporkan jika tidak ada struct yang memiliki nama tersebut.

### Menghapus field

`wails3 edit data remove-field` menolak menghapus field yang digunakan oleh tampilan atau yang berisi nilai dalam record. Dengan `--force`, field tersebut dihapus dari struct, sedangkan kolom beserta nilainya tetap berada dalam basis data. `add-field` dengan nama dan tipe yang sama akan mengembalikannya beserta seluruh nilainya.

## Menambahkan hook

Untuk hal yang tidak dapat dilakukan tanpa kode, tambahkan hook. Hook adalah method pada struct yang dihasilkan, dalam file buatan Anda sendiri di sebelahnya:

```sh
wails3 edit data hook note BeforeSave
```

```go
func (n *Note) BeforeSave() error {
	n.Mood = "checked by a hook"
	return nil
}
```

Hook adalah kode Go, jadi yang satu ini memang memerlukan build. `BeforeSave` dapat mengubah catatan atau mengembalikan error untuk menghentikan penyimpanan, sedangkan `BeforeDelete` adalah padanannya untuk penghapusan. Tipe yang dibuat dari file tidak memiliki method, sehingga saat file lebih baru daripada build, hook tidak dijalankan; log dan perintah sama-sama menyatakannya.

## Beralih dari tanpa kode

Untuk sepenuhnya beralih dari pendekatan tanpa kode, tulis model dengan nama yang sama. Tipe `Notes` di samping `note_gen.go`, dengan properti `Rows` dan `Current` serta `New`, `Save`, `Delete`, dan `Remove`, mengambil alih sumber data tanpa mengubah tampilan. Satu tindakan dalam Go hanya menggantikan tindakan tersebut. `datasource.New` dan `datasource.Bind` di `pkg/fluidui/view/datasource` menyediakan `data-source` dalam Go biasa, sedangkan `fluidui.List` dan `fluidui.FormOf` menerima bagian-bagiannya apa adanya.

## Saat build tidak cocok dengan file-nya

Build `production` tanpa `note_gen.go` untuk file data tidak dapat dikompilasi karena tidak ada yang mendefinisikan hal yang digunakan tampilan. Build dengan `note_gen.go` yang lebih lama daripada file data akan menolak untuk dimulai dan menjelaskan alasannya. `wails3 build` menghasilkannya terlebih dahulu, sehingga Anda hanya akan mengalami hal ini dari `go build` langsung yang tidak melakukannya.
Sinkronisasi menolak dua objek dengan nama yang sama, dua field dengan satu ID, struct yang juga Anda tulis secara manual, dan field yang dihapus dari file data tanpa `remove-field`.

Aplikasi yang sama, yang ditulis dalam Go, tersedia di [Membuat aplikasi catatan](/experimental/fluidui/notes-app/) dalam satu file, dan dijelaskan langkah demi langkah di [Catatan dalam Go dengan FluidUI](/tutorials/05-notes-fluidui/).

Berikutnya: [Komponen dan tema](/experimental/constructor/components-themes/).
