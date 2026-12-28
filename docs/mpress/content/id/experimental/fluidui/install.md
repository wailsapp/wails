---
title: "Instalasi"
description: "Instal Go dan wails3, aktifkan FluidUI, lalu pastikan komputer Anda dapat menjalankannya di macOS, Windows, atau Linux."
slug: "experimental/fluidui/install"
sourcePath: "experimental/fluidui/install.md"
---

Halaman ini menyiapkan komputer Anda. Setelah selesai, `wails3` dapat membuat dan menjalankan proyek FluidUI.

## Yang Anda perlukan

Anda memerlukan [Go 1.26](https://go.dev/dl/) atau versi yang lebih baru, serta Git. Renderer dan pembentuk teks sudah menjadi bagian dari toolkit, jadi tidak ada komponen lain yang perlu diunduh untuk keduanya.

Sistem Anda juga memerlukan hal berikut:

@tabs{sync-key="platform"}
[macOS]
Xcode Command Line Tools:

```sh
xcode-select --install
```

[Windows]
Tidak ada yang lain. Kompiler C tidak diperlukan.

[Linux]
Kompiler C, `pkg-config`, serta paket pengembangan GTK 4 dan WebKitGTK 6.0. Di Ubuntu atau Debian:

```sh
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

Di distribusi lain, setelah `wails3` diinstal, `wails3 doctor` akan mencantumkan paket-paket tersebut.

Jendela FluidUI memerlukan GTK 4, sehingga `wails3` menolak `-tags gtk3` dalam proyek FluidUI.

@end

Jika Anda juga ingin menjalankannya di ponsel atau tablet, yang bersifat opsional, lihat [Ponsel dan tablet](/experimental/fluidui/mobile/) untuk mengetahui persyaratan lainnya.

## Instal Go dan wails3

Instal [Go](https://go.dev/dl/), buka terminal baru, lalu periksa instalasinya:

```sh
go version
```

Kemudian instal perintah `wails3`:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

Go menempatkannya di folder `bin` dalam `GOPATH` Anda. Folder tersebut harus ada di `PATH` Anda. Jika terminal tidak dapat menemukan `wails3`, lihat [Periksa PATH Anda](#periksa-path-anda).

## Aktifkan FluidUI

FluidUI masih bersifat eksperimental, sehingga `wails3` tidak menawarkannya sebelum Anda memintanya. Membuat proyek dari templat FluidUI dianggap sebagai permintaan tersebut:

```sh
wails3 init -n myapp -t fluid-starter
```

`wails.yaml` milik proyek menyatakan bahwa proyek tersebut adalah proyek FluidUI (`native: true`), sehingga Anda tidak perlu mengatur hal lain dalam folder itu. Aplikasi yang Anda bangun dapat berjalan di komputer tanpa pengaturan apa pun.

Agar templat FluidUI juga muncul di `wails3 init -l`, atur `WAILS_EXP_FLUIDUI`:

@tabs{sync-key="platform"}
[macOS]
```sh
export WAILS_EXP_FLUIDUI=1
```

[Windows]
Di PowerShell:

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

[Linux]
```sh
export WAILS_EXP_FLUIDUI=1
```

@end

`wails3 constructor` dan `wails3 mcp` mengaktifkan FluidUI secara otomatis. Mengatur variabel ke `0` atau `false` akan menonaktifkan FluidUI, baik dalam proyek FluidUI maupun untuk `wails3 mcp`. Pengecualiannya adalah `wails3 constructor`: perintah ini selalu mengaktifkannya. Proyek web Anda tidak berubah.

Proyek FluidUI dibangun dengan [Wake](/experimental/yaml-builds/), yaitu sistem build yang harus diaktifkan secara khusus. `wails3` mengaktifkannya untuk proyek tersebut, sehingga Anda tidak perlu mengatur `WAILS_EXP_USE_WAKE` sendiri.

## Periksa penyiapan Anda

Setelah `wails3` terinstal, minta perintah tersebut melaporkan apa yang ditemukannya:

```sh
wails3 doctor
```

Saat dijalankan di dalam proyek FluidUI, perintah tersebut menandai npm, yang hanya digunakan oleh proyek web, sebagai tidak diperlukan. Jika dijalankan di tempat lain, perintah tersebut juga meminta npm. FluidUI tidak memerlukannya.

## Komputer tanpa GPU

FluidUI merender dengan GPU. Dalam mesin virtual Windows atau Linux tanpa GPU, aktifkan rendering perangkat lunak di setiap terminal yang Anda gunakan. Tanpanya, aplikasi menolak untuk dimulai dan menjelaskan alasannya. macOS tidak memiliki renderer perangkat lunak, sehingga memerlukan GPU.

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

Saat aplikasi Anda menolak untuk dimulai, Constructor's Console menyediakan opsi yang sama dalam bentuk tombol. Aplikasi hasil build yang dijalankan dari desktop menyediakannya dalam sebuah dialog: lihat [Build dan pemaketan](/experimental/fluidui/build/).

## Periksa PATH Anda

Jika Wails sudah terinstal, periksa `wails3` mana yang dijalankan. Versi lama yang muncul lebih dahulu di `PATH` Anda tidak mengenali `constructor` atau `edit`, dan tidak memberi tahu Anda tentang hal itu: versi tersebut menampilkan bantuan lalu keluar seolah-olah tidak ada masalah. Tempatkan folder `bin` milik Go di urutan pertama, lalu periksa:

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

Jika `wails3` tidak ditemukan atau bukan versi yang baru saja Anda instal, baris `PATH` belum diterapkan pada terminal ini. `which -a wails3` (`where.exe wails3` di PowerShell) mencantumkan setiap salinan sesuai urutan percobaan menjalankannya.

## Cgo dan kompilasi silang

Anda dapat melewati bagian ini sampai perlu membangun aplikasi untuk sistem lain.

`wails3 build`, `wails3 dev`, dan Constructor membangun proyek Anda dengan cgo di macOS dan Linux, seperti saat membangun proyek web, serta tanpa cgo di Windows. `go build` biasa juga dapat digunakan. Membangun untuk sistem lain dilakukan seperti pada proyek web: dari macOS atau Linux dengan Docker atau Podman, dan dari Windows hanya untuk Windows karena kontainer tersebut tidak berjalan di sana. Tab **Alat** di Constructor menunjukkan komponen yang belum tersedia.

Untuk membangun tanpa cgo, tanpa kompiler C atau paket pengembangan, atur `CGO_ENABLED: "0"` pada setiap target macOS dan Linux di `wails.yaml`. Ponsel selalu dibangun dengan cgo, sehingga pengaturan ini diterapkan pada target desktop, bukan pada seluruh build:

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

Target-target tersebut kemudian menggunakan backend khusus Go, yang dapat membangun dan mengemasnya dari sistem lain mana pun tanpa kontainer, termasuk Windows. Target yang tidak disertakan tetap menggunakan cgo. Proyek yang mengimpor paket yang ditulis dengan cgo tidak dapat dibangun dengan cara ini.

Berikutnya: [Mulai cepat](/experimental/fluidui/first-app/).
