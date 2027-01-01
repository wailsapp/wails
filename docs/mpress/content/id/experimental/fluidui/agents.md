---
title: "Tangkapan layar dan agen AI"
description: "Agen AI dapat memeriksa, mengambil tangkapan layar, dan mengendalikan aplikasi yang sedang berjalan, serta menggambar jendela tanpa layar."
slug: "experimental/fluidui/agents"
sourcePath: "experimental/fluidui/agents.md"
---

Sejauh ini semuanya berada dalam satu file Go, sehingga agen juga dapat mengerjakannya, dan setiap proyek menyertakan
`AGENTS.md` yang menjelaskan caranya: cara menjalankannya, cara menemukan widget, serta cara kerja elemen dan
binding. Cobalah meminta perubahan, misalnya "tambahkan jumlah kata di bawah catatan".
[Tutorial: membangun dengan agen AI](/experimental/fluidui/agent-tutorial/) memandu Anda
menghubungkan agen, mulai dari membuat aplikasi hingga menambahkan komponen dan menekan apa yang
telah dibuatnya.

@image{light="/assets/fluidui/agent-light.webp" dark="/assets/fluidui/agent-dark.webp" alt="Agen sedang bekerja dengan show_input aktif: penunjuknya berada di kolom nama, dan huruf yang diketiknya ditampilkan di bawah jendela" expand}

## Ambil tangkapan layar

Agen melihat hasil kerjanya dengan cara yang sama seperti Anda:

```sh
wails3 shot                  # draw the first window to shot.png
wails3 shot --dark           # the same in dark mode
wails3 shot --width 800 --height 900 --out tall.png
```

@image{light="/assets/fluidui/wails3-shot-light.webp" dark="/assets/fluidui/wails3-shot-dark.webp" alt="Hasil gambar wails3 shot dari aplikasi awal, tanpa jendela di layar" expand}

`wails3 shot` membangun dan menjalankan proyek tanpa jendela yang terlihat, menggambar jendela pertama,
lalu berhenti, sehingga dapat digunakan di terminal dan mesin virtual. Jendela nyata di luar layar mengambil
gambar pada skala tampilan menggunakan perangkat grafis apa pun yang tersedia, termasuk perangkat lunak. Kesalahan build dikembalikan sebagai teks. Perintah ini menampilkan frame pertama: properti
berisi nilai yang diberikan oleh `main`, dan belum ada tombol yang ditekan. Atur sebuah properti sebelum
`app.Run` untuk melihat suatu status.

## Hubungkan agen

`wails3 mcp` adalah server MCP yang dimulai sendiri oleh agen untuk mengerjakan proyek. Server ini membuat
proyek dari templat, menggambarnya, serta mengedit tampilan dan file data. Tambahkan server ini di folder tempat
agen akan bekerja karena server hanya bekerja di dalam folder tersebut:

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

Agen lain menggunakan `{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`.
Server memberikan tokennya sendiri kepada agen. Alatnya untuk proyek Go adalah
`wails_project_templates`, yang mencantumkan templat, `wails_project_init`, yang membuat
proyek dari salah satunya, dan `wails_project_shot`, yaitu `wails3 shot` dengan gambar yang dikembalikan.
Alat lainnya dijelaskan dalam [Bekerja dengan agen AI](/experimental/constructor/agents/).

## Gunakan aplikasi yang sedang berjalan

Untuk menggunakan aplikasi yang sedang berjalan, agen juga memerlukan alamat loopback untuk mengaksesnya.
Alamat ini ditujukan untuk aplikasi desktop: aplikasi iOS tidak menyediakannya.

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

### Tambahkan server aplikasi

Setelah jendela terbuka, server tersebut menyajikan [MCP](https://modelcontextprotocol.io) di `http://127.0.0.1:8765/mcp`, dan
hal itu tercantum dalam log. Tambahkan server tersebut ke agen:

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp   # Claude Code
codex mcp add app --url http://127.0.0.1:8765/mcp               # Codex
```

### Alat untuk aplikasi yang sedang berjalan

Server menyediakan alat berikut kepada agen:

| Alat | Fungsi |
| --- | --- |
| `inspect` | Setiap widget: ID yang Anda berikan, jenisnya, teksnya, posisinya di layar, serta apakah widget tersebut memiliki fokus, tersembunyi, atau dinonaktifkan. Area gulir juga memberikan `scroll_x`, `scroll_y`, dan `scrolling`, sedangkan `settled` menunjukkan apakah pengguliran halus masih bergerak |
| `input` | Klik, pengguliran, tombol, dan teks, secara berurutan seperti yang dilakukan seseorang. Balasannya ringkas; lihat di bawah |
| `screenshot` | Tampilan jendela yang digambar oleh GPU |
| `view_trace` | Yang terjadi sebagai hasilnya: peristiwa, tindakan, dan setiap properti yang berubah |
| `show_input` | Menggambar penunjuk agen, kliknya, dan tombol yang diketiknya ke dalam jendela, sehingga tangkapan layar dan rekaman menampilkannya seperti pada gambar di atas |
| `logs` | Log aplikasi, seperti yang ditampilkan oleh konsol browser. Lihat di bawah |
| `frame_timing` | Seberapa mulus jendela digambar. Lihat di bawah |
| `start_video`, `stop_video` | Rekaman jendela |
| `list_properties`, `get_property`, `set_property` | Properti bernama, yang dibaca dan diubah. Lihat di bawah |
| `windows`, `select_window`, `raise_window` | Jendela yang terbuka, jendela yang menjadi sasaran alat lainnya, serta permintaan untuk membawanya ke depan. Lihat di bawah |
| `close_window` | Meminta jendela ditutup, seperti ketika tombol tutupnya ditekan |
| `add_components`, `replace_components` | Mengubah widget hanya di memori untuk eksperimen, sehingga perubahan hilang setelah aplikasi dimulai ulang |

### Balasan input

`input` membalas dengan `ok`, `focused` (ID widget yang memiliki fokus), `viewport`, dan `settled`,
bukan seluruh hierarki, yang berukuran sekitar 58 KB untuk setiap klik. Atur `"inspect": "changed"` agar juga
mendapatkan widget yang status atau batasnya berbeda dari balasan `inspect` atau `changed`/`full`
terakhir, dengan ID yang telah hilang sebagai `removed`, atau `"inspect": "full"` untuk setiap widget.
`add_components` dan `replace_components` menerima opsi yang sama dan secara default menggunakan `changed`.
Pengguliran halus dianimasikan selama beberapa frame. Batch `input` yang menggulir akan menunggu hingga
3 detik sampai pengguliran berhenti sebelum membalas, sehingga `bounds` menunjukkan posisi widget,
dan `settled` menunjukkan apakah pengguliran telah berhenti.

### Jendela tersembunyi

Jendela yang tertutup jendela lain atau diminimalkan mungkin berhenti digambar karena compositor Wayland, termasuk
milik GNOME, tidak mengirimkan frame ke jendela tersembunyi, sedangkan jendela hanya diperbarui saat digambar.
Setelah sekitar 2 detik tanpa frame, `inspect`, `list_properties`, `get_property`, dan
`frame_timing` memberikan jawaban berdasarkan frame terakhir yang digambar, dengan `"stale": true` dan
`last_frame_age_ms`. Alat yang memerlukan frame, seperti `input` dan `screenshot`, langsung gagal
dengan pesan "the window isn't drawing", alih-alih menunggu 30 detik. Tampilkan kembali jendela tersebut dan
alat akan berfungsi lagi. `raise_window` hanya meminta sistem jendela untuk menaikkan dan memfokuskan jendela,
dan compositor mungkin menolaknya. GNOME di Wayland mengabaikan permintaan fokus dari program, meskipun
alat membalas bahwa permintaan tersebut telah dikirim. Jika jendela tidak muncul ke depan, bawa sendiri ke depan.

Di Linux, jendela yang dibuat tersembunyi, seperti jendela yang ditampilkan oleh ikon baki sistem, tidak memiliki konten hingga pertama kali ditampilkan. Karena itu, `windows` tidak mencantumkannya sebelum jendela tersebut ditampilkan.

### Alamat sedang digunakan

Jika proses sebelumnya masih menggunakan alamat tersebut, log langsung menyatakannya dan jendela menunggu hingga
30 detik sampai proses itu berhenti, seperti yang diperlukan `wails3 dev` ketika memulai build baru sebelum
build lama berhenti.

### Papan klip

Di bawah `WAILS_FLUIDUI_MCP`, papan klip setiap jendela bersifat privat untuk sesi agen, sehingga
pengujian tidak menyentuh data Anda. Salin dan tempel di dalam aplikasi berfungsi, tetapi
menempelkan teks yang disalin dari program lain tidak menghasilkan apa pun. Atur
`WAILS_FLUIDUI_MCP_CLIPBOARD=system` untuk menggunakan papan klip sistem sebagai gantinya.

### Build ulang

Setiap penyimpanan di bawah `wails3 dev` memulai ulang aplikasi pada alamat yang sama, serta memulihkan
properti dan apa yang telah diketik.

### Properti

`list_properties` mencantumkan properti bernama milik aplikasi, masing-masing beserta tipe dan
nilainya dalam Go, sedangkan `get_property` membaca salah satunya. Nama-nama inilah yang dipertahankan saat build ulang, misalnya
`name.value` untuk properti yang diikat ke kolom `name`. Lihat
[Pertahankan status saat build ulang](/experimental/fluidui/rebuild-state/). `set_property` mengubah
satu properti ketika aplikasi berjalan, seperti yang dilakukan sebuah kontrol, sehingga apa pun yang terikat padanya ikut berubah. Nilainya
berupa JSON dengan tipe properti tersebut, misalnya `"Ada"` atau `5`, dan nilai dengan tipe yang salah
akan ditolak. `fluidui.Nav` menerima sebuah posisi, misalnya `"settings"`, atau seluruh riwayat,
`{"entries": ["home", "settings"], "at": 1}`. Properti rahasia dicantumkan tanpa nilai dan tidak dapat
dibaca atau diubah. `view_trace` menampilkan setiap perubahan sebagai `set from outside`.

### Log

`logs` mengembalikan apa yang ditulis aplikasi dengan paket `log` milik Go sejak jendela pertamanya
dibuka, termasuk logger default slog dan pesan milik toolkit, sebagaimana ditampilkan oleh
konsol browser. Teruskan `next` dari balasan terakhir sebagai `since` untuk hanya membaca data
baru. Alat ini tidak melihat data yang ditulis langsung ke stderr, atau logger dengan handler
sendiri, seperti logger aplikasi Wails. Agar data tersebut juga dapat dibaca, buat log melalui
`slog.Default()`. Sebanyak 2000 baris terakhir disimpan.

### Waktu frame

`frame_timing` mengukur seberapa mulus jendela dirender. Panggil dengan `"reset": true`, lakukan tindakan yang ingin diukur (gulir daftar panjang, buka halaman), lalu panggil lagi. Untuk setiap frame yang mengubah tampilan, alat ini melaporkan waktu sejak frame sebelumnya dan waktu CPU yang diperlukan, sebagai p50, p95, p99, dan nilai paling lambat dalam milidetik, serta proporsi frame tersebut yang lebih lambat daripada satu siklus penyegaran pada 60, 120, dan 144 Hz. Saat agen terhubung, jendela juga merender frame yang tidak mengubah apa pun dengan laju tetap yang tidak melebihi laju layar. Frame tersebut dihitung dalam jumlah frame per detik, tetapi tidak dalam penghitungan waktu. Input agen sendiri ditangani pada frame berikutnya, sehingga perubahan pertama setelah klik harus menunggu satu frame: ukurlah pengguliran dan animasi, yang merender frame demi frame, bukan klik tunggal. Waktu GPU sendiri tidak diukur.

### Akses

`wails3 dev` biasa menonaktifkan fitur ini karena apa pun di komputer Anda dapat mengakses alamat tersebut, dan aplikasi yang telah dibangun sama sekali tidak dapat menyediakannya.

Berikutnya: [Tutorial: membangun dengan agen AI](/experimental/fluidui/agent-tutorial/).
