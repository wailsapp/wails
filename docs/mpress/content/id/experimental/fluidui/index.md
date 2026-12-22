---
title: "FluidUI"
description: "Bangun aplikasi desktop native dalam Go tanpa frontend web: satu berkas Go, digambar oleh GPU, dan dapat dilihat oleh agen AI."
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="Dasbor penjualan yang digambar oleh FluidUI: petak statistik, diagram garis, diagram donat, diagram batang, dan tabel pesanan terbaru, dalam tema gelap" expand}

*Contoh `demo-dashboard`, digambar pada GPU. `wails3 init -n dashboard -t demo-dashboard` membuat aplikasi Anda sendiri.*

@note{type="caution" title="Eksperimental"}
FluidUI adalah eksperimen yang harus diaktifkan secara khusus. Fitur ini tetap nonaktif sampai Anda [mengaktifkannya](#aktifkan), dan API serta format berkasnya dapat berubah antar-rilis.

@end

FluidUI memungkinkan Anda membangun aplikasi desktop native dalam Go tanpa frontend web. Anda menulis seluruh antarmuka secara manual dalam satu berkas Go, GPU menggambarnya, dan agen AI dapat melakukan hal yang sama serta melihat hasil buatannya.

**Panduan ini memerlukan waktu sekitar 15 menit.** Anda akan memasang toolkit, membuat aplikasi, membaca kodenya baris demi baris, menulis aplikasi catatan dalam satu berkas, mengubah tampilannya, memungkinkan agen melihatnya, lalu membangunnya. Views—widget yang sama yang dideskripsikan dalam berkas teks biasa—dan [Constructor](/experimental/constructor/), editor visual untuk Views, bersifat opsional dan memiliki halaman tersendiri.

## Persyaratan

Anda memerlukan [Go 1.26](https://go.dev/dl/) atau versi yang lebih baru serta Git. Go akan mengunduh sendiri toolchain lebih baru yang diperlukan. Renderer, Ebitengine yang telah dimodifikasi, dan pembentuk teks merupakan bagian dari toolkit, sehingga tidak ada hal lain yang perlu dipasang atau disiapkan. Jika Go belum terpasang, `wails3` akan memberi tahu Anda beserta lokasi untuk mendapatkannya. Pasang Go, buka terminal baru, lalu jalankan kembali perintah tersebut.

### Persyaratan sistem

Kebutuhan lain untuk sistem Anda:

@tabs{sync-key="platform"}
[macOS]
Xcode Command Line Tools:

```sh
xcode-select --install
```

[Windows]
Tidak ada yang lain. Kompiler C tidak diperlukan.

[Linux]
Kompiler C, `pkg-config`, serta paket pengembangan GTK 4 dan WebKitGTK 6.0. Pada Ubuntu atau Debian:

```sh
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

`wails3 doctor` mencantumkan paket tersebut untuk distribusi Anda.

Jendela GPU memerlukan GTK 4, sehingga `wails3` menolak `-tags gtk3` pada proyek-proyek ini.

@end

`wails3 build`, `wails3 dev`, dan Constructor membangun proyek Anda dengan cgo pada macOS dan Linux, sebagaimana pada proyek web, serta tanpa cgo pada Windows. Pembangunan untuk sistem lain bekerja seperti pada proyek web: dari macOS atau Linux menggunakan Docker atau Podman, dan dari Windows hanya untuk Windows karena kontainer tidak berjalan di sana. Tab **Tools** di Constructor menunjukkan komponen yang belum tersedia.

`go build` biasa juga dapat digunakan.

Untuk membangun tanpa cgo, kompiler C, atau paket pengembangan, tetapkan `CGO_ENABLED: "0"` pada setiap target macOS dan Linux di `wails.yaml`. Ponsel selalu dibangun dengan cgo, jadi tetapkan opsi tersebut pada target desktop, bukan pada keseluruhan build:

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

Target-target tersebut kemudian menggunakan backend yang hanya memakai Go, sehingga dapat dibangun dan dikemas dari sistem lain mana pun tanpa kontainer, termasuk Windows. Target yang tidak disertakan tetap menggunakan cgo. Proyek yang mengimpor paket yang ditulis dengan cgo tidak dapat dibangun dengan cara ini.

### Ponsel dan tablet

Untuk menjalankannya juga pada ponsel atau tablet, yang bersifat opsional, Anda memerlukan Xcode pada Mac, atau Android SDK, NDK, dan JDK. Lihat [Ponsel dan tablet](/experimental/fluidui/mobile/).

### Periksa penyiapan Anda

`wails3 doctor` menampilkan komponen yang ditemukannya. Jalankan perintah ini di dalam proyek FluidUI; perintah tersebut akan menandai npm, yang hanya digunakan oleh proyek web, sebagai tidak diperlukan dan tidak memperhitungkannya dalam status kesiapan. Jika dijalankan di tempat lain, perintah ini juga akan meminta npm.

### Mesin tanpa GPU

Tampilan dirender oleh GPU. Di mesin virtual Windows atau Linux tanpa GPU, jalankan perintah ini di setiap terminal yang Anda gunakan; jika tidak, aplikasi akan menolak untuk dimulai dan memberi tahu alasannya. macOS tidak memiliki perender perangkat lunak, sehingga memerlukan GPU.

@tabs{sync-key="platform"}
[Windows]
Di PowerShell:

```powershell
$env:WAILS_FLUIDUI_SOFTWARE = "1"
```

[Linux]
```sh
export WAILS_FLUIDUI_SOFTWARE=1
```

@end


Console di Constructor menyediakan opsi yang sama sebagai tombol ketika aplikasi Anda menolak dimulai, sedangkan aplikasi hasil build yang dimulai dari desktop menawarkannya dalam dialog: lihat [Bangun dan kemas](/experimental/fluidui/build/).

## Aktifkan

FluidUI adalah eksperimen, sehingga `wails3` membiarkannya nonaktif sampai Anda meminta untuk mengaktifkannya. Pasang `wails3` dengan cara biasa:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

Anda memilih untuk mengaktifkannya dengan membuat proyek dari templat FluidUI:

```sh
wails3 init -n myapp -t fluid-starter
```

`wails.yaml` milik proyek menyatakan bahwa proyek tersebut adalah proyek FluidUI (`native: true`), sehingga di folder itu `wails3 build`, `wails3 dev`, `wails3 edit`, dan `wails3 constructor` dapat digunakan tanpa pengaturan tambahan. Aplikasi yang Anda bangun dengan FluidUI dapat berjalan di komputer mana pun tanpa pengaturan apa pun.

`wails3 constructor` dapat digunakan di mana pun tanpa pengaturan apa pun. Untuk melihat templat FluidUI di `wails3 init -l`, tetapkan `WAILS_EXP_FLUIDUI`. Untuk Bash atau Zsh:

```sh
export WAILS_EXP_FLUIDUI=1
```

Di PowerShell pada Windows:

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

Menetapkannya ke `0` atau `false` akan menonaktifkan FluidUI, baik dalam proyek maupun untuk `wails3 mcp`.
`wails3 constructor` merupakan pengecualian: perintah ini selalu mengaktifkan FluidUI. Tanpa proyek FluidUI atau pengaturan tersebut, tidak ada yang berubah pada proyek maupun alur kerja Anda yang sudah ada.

Proyek FluidUI dibangun dengan [Wake](/experimental/yaml-builds/), sistem build opsional yang sama, dan `wails3` mengaktifkannya secara otomatis untuk proyek tersebut. Anda tidak perlu menetapkan `WAILS_EXP_USE_WAKE` sendiri.

### Periksa PATH Anda

Jika Wails sudah terpasang, periksa `wails3` mana yang dijalankan. Versi lebih lama yang muncul lebih dahulu dalam `PATH` Anda tidak mengenali `constructor` atau `edit` dan tidak memberitahukannya: versi tersebut menampilkan bantuan lalu keluar seolah-olah tidak ada masalah. Tempatkan folder bin milik Go di urutan pertama, lalu periksa:

@tabs{sync-key="platform"}
[macOS]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

[Windows]
Di PowerShell:

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
wails3 version
```

[Linux]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

@end

Jika `wails3` tidak ditemukan atau bukan versi yang baru saja Anda pasang, baris `PATH` belum diterapkan pada terminal ini. `which -a wails3` (`where.exe wails3` di PowerShell) mencantumkan setiap salinan sesuai urutan percobaan menjalankannya.

## Buat aplikasi

Buat proyek:

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

### Jalankan untuk pertama kali

Saat pertama kali dijalankan, `wails3 init` menyelesaikan dependensi modul Go, dan build pertama mengompilasi toolkit, sehingga proses ini memerlukan waktu satu atau dua menit. Setelah itu, sebuah jendela terbuka dan menanyakan siapa Anda. Ketik nama, lalu tekan **Sapa**. Biarkan aplikasi tetap berjalan untuk halaman berikutnya.

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="Aplikasi awal: judul yang menanyakan siapa Anda, kolom nama, dan tombol Sapa" expand}

### Berkas proyek

Berikut berkas yang akan Anda gunakan:

| Berkas | Kegunaannya |
| --- | --- |
| `main.go` | Seluruh aplikasi |
| `AGENTS.md` | Petunjuk bagi agen AI yang mengerjakan proyek |
| `wails.yaml`, `build/` | Cara aplikasi dibangun dan dikemas, serta gambar yang digunakannya |

### Opsi proyek

Proyek ini memiliki repositori Git dan commit pertama. Tambahkan `--no-git` untuk tidak menyertakannya, dan `--look australis` untuk memulai dengan tampilan lainnya. `wails3 init -l` mencantumkan opsi lainnya. Tanpa `-t`, `wails3 init` membuat frontend web Wails biasa, atau menggunakan templat yang Anda simpan dalam pengaturan default Wails.

### Mulai dari tata letak

Templat-templat ini juga `main.go`, masing-masing dengan kerangka umum aplikasi yang sudah ditata dan siap diisi. Gunakan salah satunya sebagai pengganti `fluid-starter`, seperti dalam `wails3 init -n hello -t fluid-sidebar`:

| Templat | Deskripsi |
| --- | --- |
| `fluid-sidebar` | Jendela standar: bilah sisi berisi halaman pada latar buram sistem, di samping area konten berwarna solid |
| `fluid-tray` | Aplikasi di baki sistem, atau bilah menu pada macOS, dengan ikon yang membuka panel kecil |
| `fluid-navbar` | Bilah navigasi di bagian atas, di atas bilah sisi berisi halaman dan halaman yang Anda pilih |
| `fluid-list-detail` | Daftar di samping detail entri yang dipilih, dengan pemisah yang dapat Anda seret |
| `fluid-wizard` | Asisten penyiapan: langkah-langkah, bilah kemajuan, Kembali, dan Berikutnya |
| `fluid-launcher` | Peluncur perintah tanpa bingkai seperti Spotlight, yang dapat ditampilkan kembali dengan pintasan global |

README setiap proyek menjelaskan letak setiap bagian dan apa yang perlu diubah terlebih dahulu.

## Panduan

Bacalah secara berurutan: setiap halaman melanjutkan halaman sebelumnya.

1. [Mulai cepat](/experimental/fluidui/first-app/)
2. [Membuat aplikasi catatan](/experimental/fluidui/notes-app/)
3. [Jendela](/experimental/fluidui/windows/)
4. [Tema dan skin](/experimental/fluidui/themes/)
5. [Tangkapan layar dan agen AI](/experimental/fluidui/agents/)
6. [Membangun dan mengemas](/experimental/fluidui/build/)
7. [Ponsel dan tablet](/experimental/fluidui/mobile/)
8. [Referensi perintah](/experimental/fluidui/reference/) dan [komponen](/experimental/fluidui/reference/components/)
9. [Batasan yang diketahui](/experimental/fluidui/what-to-expect/)

Tiga panduan membahas lebih jauh daripada tutorial: [Latar belakang](/experimental/fluidui/backgrounds/), untuk warna, gradien, atau gambar di belakang elemen apa pun; [Gerakan](/experimental/fluidui/motion/), untuk membuatnya bergerak; dan [Galeri komponen](/experimental/fluidui/components/), sebuah proyek yang memuat setiap komponen.

Berikutnya: [Mulai cepat](/experimental/fluidui/first-app/).

## Beri tahu kami apa yang Anda temukan

FluidUI adalah sebuah eksperimen, jadi kami ingin mendengar pengalaman Anda. Postinglah di [kategori Experiments di GitHub Discussions](https://github.com/wailsapp/wails/discussions/categories/experiments). Sampaikan apa yang Anda coba, apa yang terjadi, dan platform Anda. Tangkapan layar akan membantu. Kami terutama ingin mengetahui bagian panduan ini yang tidak lagi berfungsi serta apa yang ingin Anda bangun tetapi tidak dapat Anda wujudkan.
