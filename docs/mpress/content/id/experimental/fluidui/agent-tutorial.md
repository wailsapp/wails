---
title: "Tutorial: membangun dengan agen AI"
description: "Hubungkan agen pemrograman ke Wails, minta agen tersebut membuat aplikasi dan menambahkan komponen, lalu tekan hasil buatannya."
slug: "experimental/fluidui/agent-tutorial"
sourcePath: "experimental/fluidui/agent-tutorial.md"
---

Dalam tutorial ini, agen pemrograman mengerjakan semuanya sementara Anda mengamati. Agen tersebut membuat aplikasi, melihat hasil gambarnya, menambahkan sebuah komponen dan menggunakannya tiga kali, lalu menekan tombol-tombol dalam aplikasi yang sedang berjalan. Pada paruh kedua, agen menambahkan komponen ke proyek yang terdiri dari tampilan, mula-mula sebagai berkas lalu di Constructor sementara Anda mengamati.

@image{light="/assets/fluidui/agent-tutorial-light.webp" dark="/assets/fluidui/agent-tutorial-dark.webp" alt="Aplikasi yang dibuat agen dalam tutorial ini: formulir sapaan di atas tiga ubin, yang dibuat dari satu komponen" expand}

Proses ini memerlukan waktu sekitar 20 menit. Anda memerlukan:

- `wails3` yang telah diinstal dengan FluidUI diaktifkan, seperti dijelaskan dalam [Aktifkan](/experimental/fluidui/#turn-it-on). `wails3 doctor` harus berhasil.
- Agen yang mendukung [MCP](https://modelcontextprotocol.io). Perintah di sini ditujukan untuk [Claude Code](https://claude.com/claude-code), disertai padanannya untuk Codex dan untuk agen apa pun yang membaca konfigurasi JSON standar.

## Tiga server

Agen mengakses Wails melalui tiga server MCP. Anda akan menggunakan semuanya:

| Server | Cara memulainya | Yang dilakukan agen dengannya |
| --- | --- | --- |
| `wails3 mcp` | Agen memulainya | Membuat proyek, menggambarnya, mengedit tampilan, komponen, dan berkas data, serta melakukan build |
| Aplikasi yang sedang berjalan | `WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev` | Melihat widget, mengeklik dan mengetik, mengambil tangkapan layar, serta membaca apa yang terjadi |
| Constructor | **Komponen baru**, lalu **Minta agen membuatnya** | Membangun komponen di Component Editor sementara Anda mengamati, satu langkah Urungkan pada satu waktu |

Agen juga membaca `AGENTS.md`, yang tersedia di setiap proyek baru. Berkas tersebut merupakan panduan untuk jenis proyek itu: cara menjalankannya, cara kerja widget, state, dan komponen, serta kegunaan setiap alat. `CLAUDE.md` di sampingnya mengarahkan Claude Code ke berkas tersebut.

Server-server ini bukan server [LLM Control (MCP)](/guides/mcp-service/), yang ditujukan untuk aplikasi web yang dibuat dengan tag `mcp`.

## 1. Hubungkan `wails3 mcp`

### Tambahkan server

Buat folder tempat agen bekerja, lalu tambahkan server di sana:

```sh
mkdir agent-apps
cd agent-apps
claude mcp add wails -- wails3 mcp
```

### Agen lain

Untuk Codex, `codex mcp add wails -- wails3 mcp`. Agen lain dapat menggunakan konfigurasi ini:

```json
{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }
```

### Periksa koneksi

Pastikan koneksi berhasil:

```sh
claude mcp list
```

```text
wails: wails3 mcp - ✔ Connected
```

### Tempat server bekerja dan tokennya

Agen memulai server di folder tempatnya bekerja, dan server hanya bekerja di dalam folder tersebut. Instruksi server, yang dibaca agen saat terhubung, menyertakan token. Agen mengirimkannya sebagai `token` bersama setiap alat yang mengubah sesuatu atau memulai proses; alat yang hanya membaca atau menggambar tidak memerlukannya. Anda tidak perlu menyalinnya.

`claude mcp add` membatasi server hanya untuk folder ini. Jika menggunakan `--scope project`, perintah tersebut menulis `.mcp.json` sebagai gantinya agar tersedia bagi semua orang yang membuka folder itu. Claude Code kemudian mencantumkannya sebagai "Menunggu persetujuan" hingga Anda memulai `claude` di sana dan menyetujuinya.

## 2. Minta agen membuat aplikasi

### Minta agen membuat aplikasi

Mulai agen di `agent-apps`, lalu minta:

```text
Use the wails MCP server to make a native Wails application called pulse. It has a
greeting form, and under it two tiles: Visits 1,204 and Sign-ups 87. Show me a picture.
```

### Yang dipanggil agen

Amati apa yang dipanggilnya:

1. `wails_project_templates` mencantumkan templat. Templat bertanda `native` digambar pada GPU tanpa frontend web. `fluid-starter` adalah templat kosong, sedangkan enam tata letak, seperti `fluid-sidebar` dan `fluid-tray`, menyediakan struktur awal aplikasi yang sudah ditata.
2. `wails_project_init` dengan `name: pulse` dan `template: fluid-starter` membuat `agent-apps/pulse`, lalu mengembalikan isinya.
3. Agen membaca `pulse/AGENTS.md` dan `main.go`, lalu mengubah `main.go` dengan alat berkasnya sendiri. Seluruh antarmuka berada dalam satu berkas tersebut.
4. `wails_project_shot` melakukan build aplikasi dan menggambar jendela pertamanya tanpa menampilkan jendela di layar, lalu mengembalikan gambarnya. Jika build gagal, pesan kompilator dikembalikan sebagai gantinya, masing-masing disertai berkas dan baris, lalu agen memperbaiki kode dan mencoba lagi.

### Ukuran jendela dan gambar

Jendela awal berukuran 420 × 220, dan tangkapan hanya menampilkan bagian yang muat di dalamnya. Pada gambar pertama, agen kemungkinan akan melihat ubin terpotong atau terimpit, lalu menaikkan `Width` dan `Height` di `FluidUIWindowOptions`, sesuai petunjuk `AGENTS.md`. Ukuran 560 × 300 cukup untuk formulir dan satu baris ubin. Gambar dirender sesuai skala layar: 1120 × 600 pada Mac Retina, dan 560 × 300 pada layar dengan skala 100%.

Jika agen justru membuat aplikasi web, berarti agen memilih templat default. Mintalah `fluid-starter` dengan menyebut namanya.

## 3. Tambahkan komponen

### Minta perubahan

Minta perubahan yang memerlukan bagian antarmuka yang sama lebih dari sekali:

```text
Make the tile a component, and add a third one: Revenue £3,420.
```

### Komponen dalam Go

Dalam Go, komponen adalah fungsi yang mengembalikan `Element`. Agen menulis komponen seperti ini karena `AGENTS.md` menunjukkan caranya:

```go
// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

```go
visits, signups, revenue := fluidui.NewProperty("1,204"), fluidui.NewProperty("87"), fluidui.NewProperty("£3,420")
fluidui.FlexRow(
	statTile("Visits", visits),
	statTile("Sign-ups", signups),
	statTile("Revenue", revenue),
).Gap(12)
```

### Yang membuatnya dapat digunakan kembali

Ada dua hal yang membuatnya dapat digunakan kembali. Komponen ini tidak memerlukan ID sendiri, sehingga dapat digunakan lebih dari sekali dalam sebuah jendela: elemen yang dibuatnya diidentifikasi berdasarkan posisinya. Selain itu, komponen ini menerima nilainya sebagai `fluidui.Ref`, sehingga nilainya dikendalikan oleh sebuah properti. Tetapkan `revenue` dari sebuah aksi, dan tile akan mengikuti perubahan tersebut. `Grow(1).Basis(fluidui.Px(0))` membuat ketiga tile memperoleh bagian baris yang sama besar.

`wails_project_shot` menampilkan hasilnya—gambar di bagian atas halaman ini—dalam jendela selebar 560. Dalam jendela yang lebih sempit, "£3,420" berpindah baris, lalu agen memperlebar jendela kembali.

## 4. Biarkan agen menggunakan aplikasi yang sedang berjalan

Tangkapan hanya merupakan frame pertama. Untuk menekan tombol, agen memerlukan aplikasi yang sedang berjalan dengan alamat loopback yang dapat diaksesnya. Di terminal Anda sendiri, dalam `agent-apps/pulse`:

@tabs{sync-key="platform"}
[macOS]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
Di PowerShell:

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

### Hubungkan ke aplikasi yang sedang berjalan

Setelah jendela terbuka, log menampilkan `View automation: http://127.0.0.1:8765/mcp`. Tambahkan server tersebut ke agen dari `agent-apps`:

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp
```

Untuk Codex, `codex mcp add app --url http://127.0.0.1:8765/mcp`. Mulai ulang agen agar dapat melihat server baru, lalu minta:

```text
In the running app, type Ada in the name field, press Greet, and show me the window.
```

### Yang dilakukan agen

Agen memanggil `inspect` untuk mendapatkan ID dan posisi setiap widget, lalu memanggil `input` untuk mengeklik kolom, mengetik, dan mengeklik **Sapa**, seperti yang dilakukan seseorang. `view_trace` menunjukkan akibat tindakan tersebut: perubahan kolom, tindakan tombol, dan sapaan yang berubah dari "Siapa Anda?" menjadi "Halo, Ada". `screenshot` mengembalikan jendela sebagaimana tampil di layar.

### Build ulang saat disimpan

Setiap kali `main.go` disimpan, aplikasi di-build ulang dan dimulai ulang pada alamat yang sama, lalu teks yang telah diketik dipulihkan. Jika suatu alat gagal selama proses mulai ulang, agen mencoba lagi. Untuk melihat tindakan agen, mintalah agen memanggil `show_input` terlebih dahulu: tangkapan layar kemudian menampilkan penunjuk, klik, dan teks yang diketiknya.

Tidak ada yang mendengarkan kecuali Anda menetapkan `WAILS_FLUIDUI_MCP`, dan aplikasi yang telah dibangun tidak dapat menyediakannya.

## 5. Komponen dalam proyek views

Proyek yang terdiri dari views mendeskripsikan antarmukanya dalam file JSON, yang diedit oleh Constructor dan digambar ulang oleh aplikasi yang sedang berjalan saat file tersebut berubah. Di sana, komponen adalah file dalam `views/components/` dan tercantum di Library Constructor. Minta:

```text
Make a views project called stats with a component stat-tile, a caption over a number.
Use it twice on the home view, for Visits 1,204 and Sign-ups 87, and show me.
```

### Tulis file komponen

Agen memanggil `wails_project_init` dengan `template: views-blank`, membaca `AGENTS.md` baru yang mendeskripsikan file komponen, lalu menulis `views/components/stat-tile.component.json` dengan `wails_view_write`:

```json
{
  "version": 1,
  "description": "A number with a caption",
  "category": "display",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 2 } }
    ]
  }
}
```

### Gunakan dalam view

Nama file menjadi tipe baru, sehingga view menggunakannya sebagai `"type": "stat-tile"`. Agen menambahkan satu baris berisi dua komponen ke `children` halaman dalam `views/home.view.json`, yang berada di `windows[0].root.children`, dan `flex-grow` dengan `flex-basis` bernilai nol membagi baris secara merata:

```json
{
  "id": "tiles",
  "type": "row",
  "style": { "gap": "12px" },
  "children": [
    { "id": "visits", "type": "stat-tile", "props": { "caption": "Visits", "value": "1,204" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } },
    { "id": "signups", "type": "stat-tile", "props": { "caption": "Sign-ups", "value": "87" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } }
  ]
}
```

### Periksa hasilnya

`wails_view_catalog` mencantumkan setiap tipe yang dapat digunakan oleh view, termasuk tipe baru tersebut. Setiap operasi tulis mengembalikan `ok` dan setiap `problems`, dengan menyebutkan file, node, dan properti yang bermasalah, lalu agen memperbaikinya sesuai keterangan tersebut. `wails_view_shot` menggambar satu view dan menampilkan nama properti yang terikat. `wails_project_shot` menggambar seluruh aplikasi dengan nilai sebenarnya. Tidak perlu membangun ulang. Aplikasi yang sedang berjalan langsung memiliki komponen tersebut begitu file ditulis.

## 6. Bangun komponen di Constructor sambil Anda mengamati

Jika Anda ingin melihat setiap perubahan saat terjadi dan membatalkan perubahan yang tidak disukai, minta agen bekerja di Constructor:

1. Buka proyek: `wails3 constructor stats`.
2. Di Library, pilih **Komponen baru…**, lalu **Minta agen membangunnya**, kemudian **Berikutnya**.
3. Beri nama, misalnya `trend-badge`, lalu jelaskan kegunaannya: "Perubahan suatu angka, naik atau turun, sebagai lencana kecil". Pilih **Berikutnya**.

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="Langkah terakhir untuk komponen baru ketika agen membangunnya: perintah yang menambahkan Constructor ke Claude Code, server MCP untuk agen lain, dan hal yang perlu diminta" expand}

### Hubungkan agen Anda

Langkah terakhir menyediakan tiga hal untuk disalin:

- **Perintah** yang menambahkan Constructor ke Claude Code, untuk dijalankan di shell yang dibuka oleh sistem Anda. Bentuknya seperti ini:

  ```sh
  cd <project> && claude mcp add --transport http constructor http://127.0.0.1:8766/mcp --header "Authorization: Bearer <token>"
  ```

  Token disimpan di komputer ini, jadi Anda cukup menambahkan server satu kali.
- **Server MCP** dalam format JSON, untuk agen lainnya.
- **Hal yang perlu diminta**: nama komponen, proyek, dan kegunaannya, dengan kalimat yang menyebutkan nama alat-alat tersebut.

Jalankan perintah, mulai agen di dalam proyek, lalu tempelkan hal yang perlu diminta. Titik di bawahnya berubah menjadi hijau dan menampilkan **Terhubung** saat agen tersambung. Anda dapat memilih **Buka editor** sekarang atau membiarkan perubahan pertama agen membukanya.

### Alat yang digunakan agen

Agen membangun dengan alat-alat berikut. Setiap perubahan menjadi satu langkah Urungkan bagi Anda, dan tidak ada yang diterapkan ke proyek hingga `component_save`:

| Alat | Fungsi |
| --- | --- |
| `component_get` | Komponen yang terbuka: properti, peristiwa, pohon, dan masalah apa pun di dalamnya |
| `component_create`, `component_open` | Memulai komponen baru atau membuka komponen yang dimiliki proyek |
| `component_catalog` | Elemen yang dapat digunakan untuk membangun komponen, dan dengan `type`, properti elemen tersebut |
| `component_set_tree`, `component_set_node` | Mengganti seluruh pohon atau mengubah satu node |
| `component_set_props` | Label, deskripsi, bagian Library, properti, dan peristiwanya |
| `component_expose` | Memungkinkan setiap penggunaan menetapkan properti node di dalamnya atau memicu peristiwa miliknya sendiri |
| `component_preview` | Gambar kanvas dan setiap status, dalam mode terang dan gelap |
| `component_save`, `component_delete` | Menulis `views/components/<name>.component.json` atau menghapus salah satunya |

Untuk lencana tersebut, agen menempatkan `badge` dan `text` yang diredupkan dalam satu baris, lalu mengekspos teks lencana sebagai `change`, variannya sebagai `tone`, dan teks tersebut sebagai `period`. Setiap penggunaan kemudian dapat menentukan `{ "change": "-3%", "tone": "danger" }`.

### Batas akses

Constructor hanya mendengarkan koneksi di komputer ini, dan hanya saat wizard atau komponen terbuka. Constructor menyediakan alat komponen dan dua alat tutorial, tetapi tidak menyediakan alat untuk mengendalikan jendela. Agen tidak mendapatkan akses ke tetikus, papan ketik, atau tombol tutup Anda.

## Jika terjadi masalah

- **Server menampilkan "Menunggu persetujuan".** Server ditambahkan dengan `--scope project`. Mulai `claude` dalam folder tersebut dan setujui, atau tambahkan lagi tanpa `--scope`.
- **"berada di luar root MCP yang diizinkan".** `wails3 mcp` hanya berfungsi di dalam folder tempat agen dimulai. Mulai agen dalam folder yang berisi proyek-proyek tersebut.
- **Alat aplikasi berhenti merespons.** Setiap penyimpanan akan memulai ulang aplikasi. Tunggu hingga `View automation` muncul dalam log, lalu coba lagi.
- **Tidak ada gambar di mesin virtual.** `wails3 shot` tidak memerlukan GPU. Untuk `wails3 dev` di Windows
  atau Linux, tetapkan `WAILS_FLUIDUI_SOFTWARE=1`.
- **Perintah Constructor menggunakan port selain 8766.** Port 8766 telah digunakan oleh proses lain, sehingga Constructor memilih port yang tersedia. Jalankan perintah yang ditampilkannya karena perintah tersebut menggunakan port yang benar.

Alat aplikasi yang sedang berjalan tercantum di
[Tangkapan layar dan agen AI](/experimental/fluidui/agents/), serta setiap alat `wails3 mcp` di
[Bekerja dengan agen AI](/experimental/constructor/agents/).

Berikutnya: [Bangun dan kemas](/experimental/fluidui/build/).
