---
title: "Perintah Constructor"
description: "Perintah wails3 untuk Constructor dan tampilan JSON yang dieditnya."
slug: "experimental/constructor/commands"
sourcePath: "experimental/constructor/commands.md"
---

Berikut adalah perintah untuk Constructor dan tampilan yang dieditnya. Perintah yang digunakan oleh setiap proyek FluidUI, seperti `wails3 dev` dan `wails3 build`, tersedia di [Referensi perintah](/experimental/fluidui/reference/).

## Membuka Constructor

| Perintah | Fungsinya |
| --- | --- |
| `wails3 constructor [path] [--start]` | Buka proyek di sini, atau buka layar Mulai untuk membuat proyek. Dengan `--start`, path tersebut menjadi lokasi awal Proyek Baru |
| `wails3 init -n <name> -t fluid-views` | Buat proyek. Tambahkan `--look australis` untuk menggunakan tampilan lainnya, atau `--no-git` agar repositori tidak disertakan |
| `wails3 edit` | Buka Constructor. Tambahkan `--view <file>` untuk memilih tampilan |

## Menambahkan tampilan dan properti

| Perintah | Fungsinya |
| --- | --- |
| `wails3 edit sync` | Buat ulang binding setelah mengubah Go; `wails3 dev` melakukannya untuk Anda |
| `wails3 edit new view\|component\|theme <name>` | Tambahkan file awal |
| `wails3 edit add property <model>.<Name> <type>` | Tambahkan properti ke kode Go suatu tampilan, lalu sinkronkan. `<type>` adalah `string`, `bool`, `float64`, `[]string`, atau struct sebagai `Note` atau `[]Note`. Jika struct tersebut belum ada, struct akan ditulis dengan `ID` dan `Title` |
| `wails3 edit add action [--trigger <text>] [--takes <Struct>] <model>.<Name>` | Tambahkan metode `func() error`, lalu sinkronkan. `--trigger` melengkapi komentarnya. `--takes Note` menjadikannya `func(row Note) error`, yang dipanggil oleh baris daftar dengan baris tersebut |

## Membaca dan mengubah kode Go

| Perintah | Fungsinya |
| --- | --- |
| `wails3 edit code get <model>.<Name>` | Cetak kode Go suatu aksi sebagai JSON, beserta hash yang diperlukan oleh `set` |
| `wails3 edit code set --hash <hash> <model>.<Name>` | Ganti kode Go suatu aksi dari stdin. Ditolak jika file telah berubah sejak `get` |
| `wails3 edit code get-file <file.go\|model\|model.Name>` | Cetak seluruh file Go sebagai JSON, termasuk file yang tidak dapat di-parse |
| `wails3 edit code set-file --hash <hash> <file.go\|model\|model.Name>` | Ganti seluruh file Go dari stdin. Teks yang tidak dapat di-parse tetap ditulis, dan hasilnya menjelaskan kesalahannya |
| `wails3 edit code where <model>.<Name>` | Cetak lokasi deklarasi properti atau aksi |
| `wails3 edit code uses <name.view.json>` | Cetak apakah setiap anggota model suatu tampilan dapat dihapus, dan alasan jika tidak dapat dihapus |
| `wails3 edit remove property [--type <type>] <model>.<Name>` | Hapus properti yang tidak digunakan oleh apa pun dalam proyek, lalu sinkronkan. Penghapusan ditolak beserta alasannya jika properti digunakan oleh tampilan atau kode Go apa pun, atau memiliki komentar |
| `wails3 edit remove action <model>.<Name>` | Hapus aksi yang masih berupa stub yang ditulis oleh `add action`, lalu sinkronkan. Aksi yang berisi kode tetap dipertahankan |

## Mengelola objek data

| Perintah | Fungsinya |
| --- | --- |
| `wails3 edit data new [--fields <fields>] <object>` | Buat objek data dan struct yang dihasilkan untuknya. Field ditentukan sebagai `title!,body:text,done:bool`; `!` menjadikan field wajib, dan jenisnya adalah `string`, `text`, `bool`, `int`, `float64`, `time`, dan `[]string`. Hasilnya berupa JSON |
| `wails3 edit data list\|show` | Cantumkan objek, atau cetak satu file data |
| `wails3 edit data add-field [--required] <object> <name[:type]>` | Tambahkan field, atau pulihkan field yang telah dihapus |
| `wails3 edit data rename-field <object> <field> <name>` | Ubah nama field dengan tetap mempertahankan ID dan nilainya, lalu ubah tampilan yang menggunakannya |
| `wails3 edit data remove-field [--force] <object> <field>` | Hapus field. Ditolak jika tampilan menggunakannya atau rekaman menyimpan nilai. Kolomnya tetap ada |
| `wails3 edit data scaffold [--view <name>] [--replace] <object>` | Tulis tampilan yang berisi daftar, formulir, Baru, Simpan, dan Hapus |
| `wails3 edit data hook <object> <BeforeSave\|BeforeDelete>` | Tambahkan stub untuk hook dalam kode Go yang ditulis manual |

## Memeriksa dan mempratinjau proyek

| Perintah | Fungsinya |
| --- | --- |
| `wails3 edit toolkit` | Perbaiki tautan proyek ke FluidUI setelah Anda memindahkan proyek |
| `wails3 edit eject [--view <file>]` | Tulis tampilan sebagai kode Go di `views/<name>_view.go`, dalam satu arah |
| `wails3 edit check --json` | Validasi tampilan, komponen, dan tema |
| `wails3 edit list --json` | Cantumkan komponen, properti, dan token tema |
| `wails3 edit shot --out <file>` | Render tampilan menjadi PNG. Teks yang di-binding menampilkan nama propertinya. `--view`, `--dark`, `--width`, dan `--height` bersifat opsional |

## Mengimpor tema

| Perintah | Fungsinya |
| --- | --- |
| `wails3 edit import theme <css> <name>` | Konversikan stylesheet shadcn |
| `wails3 edit import shadcn <directory>` | Buat daftar pekerjaan konversi |
