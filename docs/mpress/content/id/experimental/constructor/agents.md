---
title: "Bekerja dengan agen AI"
description: "Izinkan agen AI mengedit, memeriksa, dan melihat tampilan, serta menekan hasil buatannya."
slug: "experimental/constructor/agents"
sourcePath: "experimental/constructor/agents.md"
---

Tampilan, komponen, tema, dan data merupakan file biasa, sehingga agen juga dapat melakukan semua yang dijelaskan dalam panduan ini. Setiap proyek menyertakan
`AGENTS.md` yang menjelaskan caranya. Biarkan aplikasi tetap berjalan agar Anda dapat mengamatinya, lalu coba
minta perubahan, misalnya "tambahkan bagian notifikasi menggunakan komponen baru".
[Tutorial: membuat dengan agen AI](/experimental/fluidui/agent-tutorial/) menguraikan prosesnya
langkah demi langkah, termasuk pembuatan komponen di Constructor saat Anda mengamatinya.

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="Langkah terakhir komponen baru saat agen membuatnya: perintah untuk menambahkan Constructor ke Claude Code, server MCP untuk agen lain, dan permintaan yang perlu diberikan" expand}

## Alat yang dapat digunakan agen

Agen menggunakan alat yang sama dengan yang dapat Anda gunakan:

```sh
wails3 edit list --json       # every component, property and theme token
wails3 edit check --json      # problems, naming the node and property at fault
wails3 edit shot --out a.png  # a picture of the view; add --height 900 for a long one
```

Agen yang mendukung MCP dapat melakukannya secara langsung dengan `wails3 mcp`. Agen menjalankannya, dan alat tersebut
hanya bekerja di dalam folder tempat alat itu dijalankan, jadi tambahkan alat tersebut di sana:

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

Agen lain menggunakan `{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`.
Jika dijalankan secara manual di terminal, `wails3 mcp` akan menyediakan Streamable HTTP pada porta yang tersedia dan
menampilkan alamat serta token. `--stdio` dan `--http` menentukan pilihan, `--port` menetapkan porta, dan
`--root` menetapkan folder tempat agen boleh bekerja.

Alat ini memiliki alat-alat 34. Empat belas di antaranya digunakan untuk
tampilan: `wails_view_catalog`, `wails_view_files`, `wails_view_read`, `wails_view_write`,
`wails_view_check`, `wails_view_shot`, `wails_view_add_property`, `wails_view_add_action`,
`wails_view_method_read`, `wails_view_method_write`, `wails_view_file_read`,
`wails_view_file_write`, `wails_view_remove_property`, dan `wails_view_remove_action`. Delapan
alat digunakan untuk objek data dan tidak mengompilasi apa pun: `wails_data_list`, `wails_data_read`,
`wails_data_new`, `wails_data_add_field`, `wails_data_rename_field`,
`wails_data_remove_field`, `wails_data_scaffold`, dan `wails_data_add_hook`. Dua belas alat membuat dan
menjalankan proyek: `wails_project_templates`, `wails_project_init`, `wails_project_inspect`,
`wails_project_shot`, `wails_project_doctor`, `wails_project_task_list`,
`wails_project_task_run`, `wails_project_build`, `wails_project_dev_start`,
`wails_project_generate_bindings`, `wails_job_status`, dan `wails_job_stop`.
`wails_project_shot` menggambar seluruh aplikasi menggunakan nilai sebenarnya, sedangkan
`wails_view_shot` menggambar satu tampilan dan menampilkan nama properti yang terikat.

Setiap penulisan masuk ke `views/`, sehingga aplikasi yang sedang berjalan digambar ulang dan hasil kerja langsung
tersimpan. `wails_view_write` menulis file yang tidak lolos validasi, karena agen sering kali perlu
melewati keadaan seperti itu, serta mengembalikan `ok` dan `problems`, sama seperti `wails_view_check`. Penulisan memerlukan
token sesi, yang diberikan kepada agen oleh `wails3 mcp` melalui instruksinya. Tetapkan
`WAILS_MCP_TOKEN` untuk memilih token Anda sendiri.

## Izinkan agen menggunakan aplikasi yang sedang berjalan

Agar agen juga dapat melihat dan menggunakan aplikasi yang sedang berjalan, jalankan aplikasi dengan alamat
loopback:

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

Agen kemudian dapat terhubung ke `http://127.0.0.1:8765/mcp` untuk menggunakan `inspect`, `screenshot`,
dan `input`, menekan hasil yang baru dibuatnya, serta mengamati masuknya peristiwa komponen. Ini juga berfungsi
untuk jendela dari Go, seperti yang ditunjukkan dalam
[Tangkapan layar dan agen AI](/experimental/fluidui/agents/).

### Saat porta diaktifkan

`wails3 dev` biasa membiarkan fitur ini nonaktif kecuali Anda menetapkan alamat tersebut, karena apa pun di
komputer Anda dapat mengaksesnya. Run di Constructor mengaktifkannya untuk proses tersebut karena
Preview dan pemeriksaan menggunakannya: fitur ini hanya mendengarkan pada porta yang tersedia di `127.0.0.1`, dan
Console menampilkan alamatnya. Aplikasi hasil build tidak pernah menyertakannya.

## Komponen yang dibuat saat Anda mengamati

Agen dapat menulis file komponen dengan `wails_view_write`, seperti saat menulis tampilan. Untuk mengamati
agen membuat komponen dan membatalkan bagian yang tidak Anda sukai, pilih **Komponen baru…** di
Library, lalu **Minta agen membuatnya**. Langkah terakhir menyediakan perintah untuk menambahkan
Constructor ke Claude Code, server yang sama dalam bentuk JSON untuk agen lain, serta permintaan yang perlu diberikan.
**Minta agen…** di Component Editor menampilkan kembali langkah tersebut untuk komponen yang
sedang terbuka.

### Alat yang diperoleh agen

Constructor kemudian mendengarkan pada `http://127.0.0.1:8766/mcp`, atau porta yang tersedia jika porta itu sudah digunakan,
hanya di komputer ini selama wizard atau komponen terbuka. Constructor memerlukan token yang disertakan dalam
perintah. Token tersebut disimpan, sehingga perintah hanya diperlukan satu kali. Agen memperoleh alat-alat berikut,
tetapi tidak memperoleh akses ke mouse, papan ketik, atau tombol tutup Anda:

| Alat | Fungsi |
| --- | --- |
| `component_get` | Komponen yang terbuka: nama dan filenya, status penyimpanannya, properti, peristiwa, struktur pohon, `ok`, dan `problems` |
| `component_create`, `component_open` | Memulai komponen baru, dengan `clone` untuk memulai dari suatu tipe, atau membuka salah satu komponen proyek |
| `component_catalog` | Dasar yang dapat digunakan untuk membuat komponen dan, dengan `type`, properti, opsi, serta peristiwa milik dasar tersebut |
| `component_set_tree`, `component_set_node` | Mengganti seluruh struktur pohon, atau mengubah `props`, `style`, atau `children` milik satu simpul |
| `component_set_props` | Label, deskripsi, bagian Library, properti, dan peristiwanya |
| `component_expose` | Memungkinkan setiap penggunaan menetapkan properti suatu simpul dengan nama tersendiri, atau mengubah peristiwa simpul menjadi salah satu peristiwa komponen |
| `component_preview` | Gambar kanvas dan setiap status, dalam mode terang dan gelap |
| `component_save` | Menulis `views/components/<name>.component.json` dan menolak apa pun yang tidak dapat dimuat |
| `component_delete` | Menghapus satu komponen; penghapusan ditolak saat masih digunakan oleh apa pun, kecuali `inline_uses` bernilai true |

Setiap perubahan merupakan satu langkah Undo, dan tidak ada yang masuk ke proyek hingga `component_save`.

Berikutnya: [Latar belakang, impor shadcn, gerakan, jendela, dan build](/experimental/constructor/more/).
