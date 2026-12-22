---
title: "Build tanpa CGO (purego)"
description: "Build aplikasi macOS dan Linux dengan CGO_ENABLED=0: tanpa toolchain C, serta kompilasi silang tanpa Docker."
slug: "experimental/purego"
sourcePath: "experimental/purego.md"
---

@note{type="caution" title="Fitur Eksperimental"}
Backend tanpa CGO bersifat opsional di balik tag build `purego` (atau `WAILS_PUREGO=1`) dan **bukan** pilihan default. Tanpa tag tersebut, build macOS dan Linux tetap menggunakan backend cgo persis seperti sebelumnya. Perilakunya dapat berubah antar-rilis.

@end

## Apa itu

Di macOS dan Linux, Wails biasanya berkomunikasi dengan pustaka UI sistem (AppKit dan WKWebView di macOS, GTK dan WebKitGTK di Linux) melalui cgo. Backend tanpa CGO melakukan pemanggilan yang sama dari Go murni menggunakan [purego](https://github.com/ebitengine/purego), yang memuat pustaka sistem saat runtime.

API aplikasi publik tidak berubah. Pilih backend saat melakukan build; kode aplikasi tidak perlu diubah. Uji aplikasi Anda pada sistem tujuan sebelum mendistribusikannya.

Manfaat yang Anda peroleh:

- **Tidak memerlukan toolchain C untuk kompilasi Go.** Build Go tidak memerlukan alat baris perintah Xcode, `gcc`, atau header pengembangan Linux. Build frontend tetap memerlukan perangkat JavaScript yang biasa digunakan.
- **Kompilasi silang tanpa Docker.** Build biner macOS atau Linux dari sistem operasi apa pun hanya dengan `go build`.

Windows sudah dapat di-build tanpa cgo dan tidak terpengaruh.

## Sebelum mengaktifkannya

Gunakan versi CLI dan framework yang sama-sama menyertakan eksperimen ini. Memperbarui CLI saja tidak menambahkan backend ke dependensi framework versi lama dalam `go.mod` aplikasi Anda. Untuk mencoba versi pengembangan, jalankan perintah berikut dari direktori aplikasi Anda:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@master
go get github.com/wailsapp/wails/v3@master
```

Kedua perintah mengikuti branch `master` yang terus berubah. Agar build dapat direproduksi, gunakan commit teruji yang sama untuk CLI dan framework. Ikuti [panduan instalasi](/getting-started/installation/) untuk menyiapkan toolchain Go dan CLI.

Backend eksperimental macOS dan Linux mendukung `amd64` dan `arm64`. Kompilasi silang membuat berkas executable untuk target yang diminta; proses ini tidak menjalankan executable tersebut pada mesin build. Uji executable pada sistem operasi dan arsitektur target.

## Cara menggunakannya

Pilih salah satu cara berikut untuk menentukan backend.

### Dengan Wails CLI

Dalam proyek yang dibuat dengan versi CLI ini, `build`, `package`, dan `dev` menggunakan backend eksperimental saat `WAILS_PUREGO` diaktifkan. Dalam shell POSIX:

```sh
WAILS_PUREGO=1 wails3 dev
WAILS_PUREGO=1 wails3 build
WAILS_PUREGO=1 wails3 package
```

Dalam PowerShell:

```powershell
$env:WAILS_PUREGO = "1"
wails3 build
```

CLI mengenali `1`, `true`, `on`, dan `yes` tanpa membedakan huruf besar-kecil serta mengabaikan spasi di sekitarnya. Nilai kosong tidak mengaktifkan eksperimen ini.

Atau teruskan tag tersebut ke satu perintah build atau pemaketan:

```sh
wails3 build -tags purego
wails3 package -tags purego
```

Saat tag ditetapkan, Taskfile standar yang telah diperbarui melakukan build dengan `CGO_ENABLED=0` menggunakan toolchain Go milik host. Misalnya, build executable Linux ARM64 dari macOS atau Windows:

```sh
wails3 build -tags purego GOOS=linux ARCH=arm64
```

Proyek lama tetap menggunakan Taskfile yang sudah ada. Bandingkan tugas build kustom dengan templat yang telah diperbarui, atau gunakan Go biasa untuk menguji backend tanpa mengubah tugas tersebut. Variabel lingkungan memilih tag dalam perintah Wails CLI; `go build` biasa memerlukan tag secara eksplisit.

### Dengan Go biasa

Build frontend Anda terlebih dahulu agar semua aset yang dirujuk oleh `go:embed` tersedia, lalu kompilasi aplikasi:

```sh
CGO_ENABLED=0 go build -tags purego,production .
```

`CGO_ENABLED=1 go build -tags purego` juga dapat digunakan: backend-nya tetap sama, sementara cgo tetap tersedia bagi bagian lain program Anda.

Untuk kompilasi silang, tetapkan juga `GOOS` dan `GOARCH`:

```sh
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -tags purego,production -o myapp .
```

Di Linux, pilih stack GTK3 dengan `-tags purego,gtk3,production`.

Untuk kembali ke backend default, hapus tag `purego` dan batalkan penetapan `WAILS_PUREGO` (`unset WAILS_PUREGO` dalam shell POSIX, atau `Remove-Item Env:WAILS_PUREGO` dalam PowerShell). Hapus juga penetapan `CGO_ENABLED=0` eksplisit saat kembali ke backend cgo macOS atau Linux.

Jika Anda melakukan build dengan `CGO_ENABLED=0` tetapi lupa menyertakan tag, build akan berhenti dengan satu pesan kesalahan yang menyebutkan cara memperbaikinya:

```
undefined: requires_CGO_ENABLED_1_or_build_tag_purego
```

## Persyaratan runtime

Aplikasi memuat pustaka sistem saat dimulai, sehingga pustaka tersebut harus terinstal pada mesin target, sama seperti pada build cgo:

| Platform | Pustaka | Versi terlama yang didukung |
|---|---|---|
| macOS | AppKit, WebKit (bagian dari OS) | Sama dengan backend cgo |
| Linux (default) | GTK 4, WebKitGTK 6.0 | GTK 4.8, WebKitGTK 2.40 (Debian 12) |
| Linux (`gtk3`) | GTK 3, WebKit2GTK 4.1 | GTK 3.24, WebKit2GTK 2.36 (Ubuntu 22.04) |

Fungsi yang lebih baru daripada versi minimum tersebut dicari saat aplikasi dimulai dan hanya digunakan jika tersedia dalam pustaka yang terinstal, sehingga satu biner dapat berjalan pada sistem lama maupun baru.

Aplikasi tetap menggunakan pustaka UI native dan dapat menautkan pustaka sistem secara dinamis, seperti libc di Linux. `CGO_ENABLED=0` tidak berarti executable yang sepenuhnya statis. Jika pustaka runtime yang diperlukan tidak tersedia, instal stack GTK/WebKit yang sesuai pada sistem tujuan; menginstal header C pada mesin build tidak memperbaiki pustaka runtime yang tidak tersedia.

## Pemaketan dan penandatanganan

Backend ini menghapus persyaratan toolchain C dari proses kompilasi. Setiap format paket tetap memiliki persyaratannya sendiri. Secara khusus, memilih `purego` tidak membuat alat deployment AppImage yang ada menjadi lintas platform. Lihat [pemaketan Linux](/guides/build/linux/).

Aplikasi macOS yang dikompilasi silang tetap memerlukan penandatanganan dan notarisasi yang sesuai sebelum didistribusikan. Installer Windows tetap memerlukan alat installernya. Lihat [pemaketan macOS](/guides/build/macos/) dan [pemaketan Windows](/guides/build/windows/). Untuk dependensi yang menggunakan cgo, `CGO_ENABLED=1` juga memerlukan compiler C serta semua header atau pustaka untuk target; memilih backend Go murni Wails tidak menghapus persyaratan dependensi tersebut.

## Validasi

Pemeriksaan binding yang dihasilkan dan `puregocheck` memeriksa simbol native, guard untuk versi opsional, dan cakupan backend. Alur kerja paritas Linux menguji GTK4 dan GTK3 dengan kedua backend, termasuk permintaan aset, isi permintaan biner, dan dispatch native; alur tersebut juga melakukan kompilasi silang untuk target Linux ARM64. Pemeriksaan kompilasi silang memastikan bahwa kode dapat di-build, sedangkan pemeriksaan runtime menguji pustaka native yang terinstal pada mesin pengujian.

[Panduan pengujian backend](https://github.com/wailsapp/wails/blob/master/v3/TESTING.md) menjelaskan probe paritas dan pengujian input menyeluruh. Saat melaporkan masalah, bedakan kegagalan kompilasi dari kegagalan runtime atau pemaketan.

## Perbedaan yang diketahui

- **Akselerator menu di Linux menggunakan pendaftaran tingkat aplikasi.** Hindari menetapkan akselerator yang saling bertentangan pada menu yang berbeda. Menghapus menu jendela secara eksplisit dengan `SetMenu(nil)` juga mencegah pintasan menu yang telah dihapus agar tidak aktif di jendela tersebut; jendela lain tetap mempertahankan menu dan pintasannya.
- **Panel buka dan simpan macOS** berjalan dalam proses sistem terpisah, sama seperti pada cgo; pengujian memastikan panel tersebut dapat dibuka dan dibatalkan dengan baik.

Menemukan hal lain? Beri tahu kami.

## Masukan

Ceritakan pengalaman Anda di utas **Build tanpa CGO** dalam bagian [Eksperimen](https://github.com/wailsapp/wails/discussions/categories/experiments): OS dan versinya, cara Anda melakukan build, serta apa yang berfungsi atau tidak. Laporan paling berguna yang dapat kami terima adalah kasus kegagalan yang menyertakan output dari `wails3 doctor`.
