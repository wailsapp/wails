---
title: "Pertahankan status saat membangun ulang"
description: "Status yang diteruskan wails3 dev dari build yang sedang berjalan ke build penggantinya, apa yang tidak disertakan, dan cara memulai tanpa mempertahankan apa pun."
slug: "experimental/fluidui/rebuild-state"
sourcePath: "experimental/fluidui/rebuild-state.md"
---

Saat Anda menyimpan file Go, `wails3 dev` membangun ulang aplikasi dan memulai build baru.
Sebelum build lama berhenti, statusnya diteruskan ke build baru. Jendela baru terbuka dengan
nilai yang Anda masukkan, tab yang sedang Anda buka, posisi gulir, dan posisi kursor teks.

Ini hanya terjadi dalam `wails3 dev` dan **Run** milik Constructor, yang menggunakannya. Menyimpan
file tampilan sama sekali tidak memicu pembangunan ulang, sehingga tidak ada yang hilang saat itu: lihat
[File tampilan](/experimental/constructor/views/). Aplikasi yang sudah dibangun tidak mempertahankan apa pun.

## Cobalah

Jalankan aplikasi awal dengan `wails3 dev`, ketik nama Anda ke dalam kolom, lalu
tekan **Sapa**. Kemudian, ubah `"Greet"` menjadi `"Say hello"` dalam `main.go` dan simpan. Aplikasi
akan dimulai ulang dengan nama Anda tetap berada dalam kolom dan sapaan tetap ditampilkan,
serta terminal menampilkan:

```text
[backend] Kept 2 values and 2 widget states across the rebuild
```

Kedua nilai tersebut adalah teks kolom dan sapaan. Kedua status widget tersebut adalah
kursor teks dalam kolom dan fokus yang tetap berada pada tombol.

## Properti dipulihkan berdasarkan nama

Properti dipulihkan jika memiliki nama. Properti memperoleh nama melalui salah satu dari dua cara.

- **Mengikatnya ke kontrol akan memberinya nama** berdasarkan ID kontrol dan apa yang ditetapkan oleh binding.
  `fluidui.Input().ID("name").BindValue(name)` memberi nama `name.value` pada properti. Kontrol
  dalam aplikasi awal tidak memiliki ID, sehingga dinamai berdasarkan posisinya: properti kolomnya
  adalah `@flex1/input1.value` dan properti judulnya adalah `@flex1/text1.text`. Nama berdasarkan posisi
  berubah saat kontrol berpindah, misalnya ketika kolom lain ditempatkan di atasnya. Karena itu, berikan
  ID kepada kontrol jika nilainya harus tetap bertahan dalam kondisi tersebut. Properti yang terikat ke beberapa kontrol
  mempertahankan nama pertamanya.
- **`Named` memberi nama pada properti yang tidak terikat ke apa pun**, seperti hitungan yang disimpan oleh kode Anda:

```go
count := fluidui.NewProperty(0).Named("count")
```

Properti tanpa nama dimulai kembali dari nilai yang diberikan oleh `main`.

`fluidui.Nav`, yang menyimpan halaman yang sedang dibuka pengguna serta riwayat mundur dan majunya,
dipulihkan dengan cara yang sama setelah diikat ke kontrol.

### Mengubah kode

Nilai awal setiap properti adalah nilai yang diberikan oleh kode, seperti `0` dalam
`fluidui.NewProperty(0)`. Properti hanya dipulihkan jika nilai awalnya sama dalam
kedua build.

| Yang Anda ubah | Setelah pembangunan ulang |
| --- | --- |
| Tidak ada yang berkaitan dengan properti | Nilainya tetap seperti sebelumnya |
| Nilai awalnya, misalnya dari `fluidui.NewProperty(0)` menjadi `fluidui.NewProperty(5)` | Properti dimulai dengan 5, sehingga hasil edit Anda terlihat |
| Kolom dalam struct yang disimpannya ditambahkan atau dihapus | Properti biasanya dimulai dengan nilai awal barunya karena nilai tersebut juga berubah |
| Tipenya, misalnya dari `int` menjadi `string` | Properti dimulai dengan nilai awalnya dan terminal menampilkan `count: its type changed from int to string, so it started fresh` |
| Anda menambahkan properti | Properti dimulai dengan nilai awalnya |

## Tindakan Anda pada jendela dipulihkan berdasarkan ID

Setiap widget memiliki ID: ID yang Anda berikan melalui `.ID(...)` atau ID berdasarkan posisinya dalam
jendela, seperti `@flex1/input2`. Dalam setiap jendela, tindakan Anda pada widget
akan dipulihkan ke widget dengan ID yang sama:

- posisi gulir suatu area gulir
- widget yang memiliki fokus
- kursor teks dan pilihan dalam kolom teks
- nilai kontrol yang tidak terikat ke apa pun, jika nilai awalnya sama dalam kedua
  build

| Kontrol | Nilainya |
| --- | --- |
| Input, Textarea | Teks |
| Checkbox, Switch, Toggle | Dicentang atau tidak |
| Slider | Angka |
| Select | Pilihan |
| Grup radio, Pagination | Pilihan |
| Tabs | Tab yang ditampilkan |
| Collapsible, Accordion | Item yang terbuka |

### Cara kontrol dipulihkan

Kontrol yang dipulihkan diatur seperti ketika seseorang mengaturnya, sehingga kode Anda mendeteksinya:
handler `OnChange` atau `OnOpenChange` dijalankan dan kotak pencarian melakukan pemfilteran kembali. Sebaliknya, kontrol
yang nilainya diisi oleh binding memperoleh nilai dari propertinya, yang dipulihkan berdasarkan
nama.

### Widget yang ditambahkan belakangan dan nama jendela

Widget yang ditambahkan oleh jendela setelah dibuka, seperti baris yang ditambahkan daftar saat datanya
tiba, memperoleh kembali statusnya ketika build baru menambahkannya.

Jendela dibedakan terlebih dahulu berdasarkan nama, kemudian berdasarkan judul. Dua jendela terbuka dengan nama yang sama dipertahankan
sesuai urutan dibukanya, sebagai `Notes` dan `Notes (2)`.

## Yang tidak pernah dipertahankan

- Properti tanpa nama. Berikan nama dengan `Named`.
- Rahasia: properti yang terikat ke kolom kata sandi atau yang ditandai dengan `MarkSecret`. Kolom
  kata sandi juga tidak mempertahankan kursor teks maupun pilihan.
- Nilai terhitung yang dibuat dengan `fluidui.Computed`. Nilai tersebut dihitung kembali dari nilai yang diikutinya.
- Nilai yang tidak kembali dalam keadaan yang sama setelah diserialisasi sebagai JSON, seperti nilai yang menyimpan
  pointer atau fungsi. Status diteruskan antarb-build sebagai JSON di dalam memori dan
tidak pernah ditulis ke disk.
- Dua properti dengan nama yang sama, misalnya properti yang dibuat sendiri oleh masing-masing dari dua jendela dan
diikat ke kontrol dengan ID yang sama. Keduanya tidak dipertahankan dan terminal menampilkan
  `count: two properties have this name, so neither was kept; give one its own with Named`.
- Apa pun yang bukan nilai: file terbuka, koneksi jaringan, goroutine.
- Status halaman web. Pemuatan ulang milik server pengembangan frontend menangani hal tersebut.

Terminal menampilkan hal yang tidak dapat dipertahankan sekali per sesi, bukan setiap kali menyimpan.

## Ketika nilai tidak dipulihkan

Periksa terminal terlebih dahulu: apa pun yang tidak dapat dipertahankan akan disebutkan di sana pada kejadian
pertama. Kemudian, periksa:

1. **Apakah properti memiliki nama?** Ikat properti ke kontrol atau panggil `Named`.
2. **Apakah nilai awalnya berubah?** Jika ya, nilai awal baru memang dimaksudkan untuk ditampilkan.
3. **Apakah widget memiliki ID yang sama dalam kedua build?** ID yang dibuat dari penghitung atau
   nilai acak akan berbeda pada setiap build.
4. **Apakah nilainya merupakan rahasia?** Rahasia tidak pernah dipulihkan.

### Ketika build lama lambat

Jika build yang sedang berjalan tidak merespons dalam waktu 1.5 detik, build baru dimulai
tanpa mempertahankan apa pun dan terminal menampilkan
`the build that was running did not answer in time (paused in a debugger?), so this one started fresh`.
Hal ini terjadi ketika aplikasi dihentikan pada breakpoint atau terlalu sibuk untuk merespons.
Constructor menjalankan kembali aplikasi yang dihentikan pada breakpoint sebelum membangun ulang, sehingga
statusnya dipertahankan.

### Windows dan perangkat seluler

Di Windows, build yang sedang berjalan berhenti sebelum build baru dimulai, sehingga statusnya diambil tepat sebelum berhenti. Status tersebut dipulihkan dengan cara yang sama.

Ponsel dan tablet tidak mempertahankan apa pun: aplikasi berjalan di perangkat, di luar jangkauan `wails3 dev`.

## Mulai tanpa mempertahankan apa pun

| Tujuan | Tindakan |
| --- | --- |
| Mulai ulang sekali tanpa mempertahankan apa pun | Ketik `n` lalu tekan Enter di terminal `wails3 dev` |
| Jangan pertahankan apa pun selama satu sesi penuh | Jalankan `wails3 dev --fresh` |
| Mulai ulang tanpa mempertahankan apa pun di Constructor | Tekan **Mulai ulang dari awal**, di samping Hentikan |

## Lihat dan ubah nilai saat aplikasi berjalan

Nama yang sama memungkinkan Anda melihat dan mengubah properti aplikasi yang sedang berjalan tanpa melakukan build ulang. Panel **Status** di Constructor mencantumkan properti tersebut: lihat [Panel Status](/experimental/constructor/visual-editor/#the-state-panel). Agen AI melakukan hal yang sama melalui alat aplikasi: lihat [Tangkapan layar dan agen AI](/experimental/fluidui/agents/).

Berikutnya: [Batasan yang diketahui](/experimental/fluidui/what-to-expect/).
