---
title: "Ponsel dan tablet"
description: "Jalankan aplikasi FluidUI di iOS dan Android dari main.go yang sama: persyaratan, cara menjalankan dan membangunnya, serta fitur yang berfungsi di ponsel."
slug: "experimental/fluidui/mobile"
sourcePath: "experimental/fluidui/mobile.md"
---

`main.go` yang sama dapat dijalankan di iPhone, iPad, atau perangkat Android. Di iOS, jendela dirender dengan Metal, sedangkan di Android dengan OpenGL ES. Tidak ada bagian kode Anda yang dikhususkan untuk satu platform. Jendela pertama yang Anda buka dengan `app.Window.NewFluidUIWindow` akan memenuhi layar, dan widget dapat menerima input sentuh maupun input dari mouse dan papan ketik. Tata letak yang dibuat untuk jendela lebar mungkin perlu dibungkus pada ponsel: langkah-langkah terakhir dalam [tutorial catatan](/tutorials/05-notes-fluidui/) menunjukkan caranya.

@carousel{label="Galeri komponen di Android"}
@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="Galeri komponen di dua ponsel Android: satu menampilkan dasbor berisi petak statistik dan kartu profil, sedangkan yang lain menampilkan bagian bagan; masing-masing berada di bawah logo Wails dan pemilih bagian" expand}

**Ponsel.** Pada layar sempit, bilah samping galeri berubah menjadi pemilih di bagian atas, dan setiap bagian memenuhi lebar layar.
---
@image{light="/assets/fluidui/mobile-tablet-light.webp" dark="/assets/fluidui/mobile-tablet-dark.webp" alt="Galeri komponen di tablet Android dalam orientasi lanskap: bilah samping bagian di sebelah kiri dan dasbor di sebelahnya" expand}

**Tablet.** Tablet memiliki cukup ruang untuk tata letak yang sama seperti desktop. Keduanya mengikuti pengaturan terang atau gelap sistem.
@end

@video{src="/assets/videos/gallery-android-av1.mp4, /assets/videos/gallery-android-h264.mp4" poster="/assets/videos/gallery-android-poster.webp" title="Galeri komponen di Android Emulator: dasbor dapat digulir, tema gelap diaktifkan, dan pemilih membuka bagan" width="540" height="1212"}

@note{type="caution" title="Baru"}
Dukungan ponsel dan tablet lebih baru daripada dukungan desktop. Pengetikan dan penginstalan telah diuji di iPhone, sedangkan fitur lainnya diuji di iOS Simulator dan Android Emulator; belum ada yang dijalankan di perangkat Android. Lihat [Batasan yang diketahui](/experimental/fluidui/what-to-expect/) untuk mengetahui fitur yang diketahui belum berfungsi.
@end

## Yang Anda perlukan

| Platform | Persyaratan tambahan |
| --- | --- |
| iOS dan iPadOS | Mac dengan Xcode lengkap, bukan hanya alat baris perintahnya |
| Android | Android SDK dengan platform-tools, platform SDK (API 36), build-tools, dan NDK (r29); JDK, seperti OpenJDK 21, untuk Gradle; serta `ANDROID_HOME` yang diatur ke SDK |

### Alat Android

`wails3 doctor` mencantumkan SDK iOS dan alat Android yang dapat dideteksinya. Untuk menginstal komponen Android dengan alat baris perintah dan membuat emulator:

```sh
sdkmanager "platform-tools" "platforms;android-36" "build-tools;36.0.0" \
           "ndk;29.0.14206865" "emulator" "system-images;android-36;google_apis;arm64-v8a"
avdmanager create avd --name wails --device pixel_7 \
           --package "system-images;android-36;google_apis;arm64-v8a"
```

Di komputer Intel atau AMD, gunakan `x86_64` sebagai pengganti `arm64-v8a` untuk emulator.

## Menjalankannya

Dari proyek Anda:

```sh
# The iOS Simulator
wails3 run --target ios/arm64
# A connected iPhone or iPad, by its identifier
wails3 run --target ios/arm64 --destination device --device <udid>
# A connected Android device, or the Android Emulator on a Mac with Apple silicon
wails3 run --target android/arm64
# The Android Emulator on a Linux or Windows PC, or an Intel Mac
wails3 run --target android/amd64
```

Setiap perintah membangun, menginstal, dan memulai aplikasi, serta menampilkan log-nya di Android. `--device` memilih perangkat atau simulator tertentu, dan diperlukan untuk iPhone atau iPad; di Android, `--emulator` menentukan nama perangkat virtual yang akan dimulai. `wails3 dev` menerima `--target` yang sama.

Aplikasi yang menyimpan data dengan `data` atau layanan SQLite akan langsung berhenti di Android Emulator pada PC, yang menjalankan Android x86_64: SQLite yang digunakan melakukan panggilan sistem yang dilarang oleh Android x86_64. Hingga masalah tersebut diperbaiki di upstream, jalankan terlebih dahulu `go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1` dan `go mod tidy` di dalam proyek. Ponsel dan emulator arm64 tidak terpengaruh.

Android Emulator harus merender menggunakan GPU komputer Anda. Emulator yang merender melalui perangkat lunak dengan SwiftShader, seperti ketika tidak tersedia GPU yang dapat digunakan, akan ditolak: aplikasi langsung terbuka lalu tertutup, dan log-nya menampilkan `hardware GPU required`. Di ponsel, belum ada pengaturan yang mengizinkan rendering melalui perangkat lunak. Karena itu, jalankan emulator dengan GPU:
`emulator -avd <name> -gpu host`.

## Membangunnya

```sh
# An .app for the iOS Simulator: bin/<product_name>-ios.app, beside the macOS .app
wails3 build --targets ios/arm64
# An AAB for Google Play: bin/<binary_name>.aab (wails3 run makes the APK it installs)
wails3 build --targets android/arm64
```

`product_name` dan `binary_name` adalah nama di bawah `project` dalam `wails.yaml`.

### Penandatanganan dan toko aplikasi

Perangkat, App Store, dan Google Play memerlukan penandatanganan: tempatkan identitas penandatanganan dan profil penyediaan di bawah `signing` dalam blok `ios` di `wails.yaml`, serta keystore di bawah `signing` dalam blok `android`. `wails3 package --targets android/arm64 --formats aab` membuat `.aab`, lalu `wails3 sign --targets android/arm64 --formats aab` menandatanganinya untuk Google Play. Anda bertanggung jawab mengunggahnya ke masing-masing toko.

iPhone, iPad, atau App Store memerlukan `.ipa` yang dibangun untuk perangkat, bukan Simulator. Tambahkan profil untuknya ke `wails.yaml`:

```yaml
profiles:
  appstore:
    targets:
      ios/arm64:
        destination: device
        formats: [ipa]
        sign: true
```

Setelah penandatanganan iOS di atas disiapkan, `wails3 package --profile appstore` membuat `bin/<binary_name>.ipa` yang telah ditandatangani. Proses ini memerlukan Mac.

## Di ponsel

### Layar dan sentuhan

- **Layar:** jendela FluidUI pertama memenuhi seluruh layar. Kontennya tetap berada di dalam area aman dan tidak tertutup takik, bilah status, maupun bilah navigasi, sedangkan area di sekelilingnya menggunakan warna halaman.
- **Sentuhan:** mengetuk, menyeret, dan menggulir berfungsi seperti pada layar sentuh lainnya. Sebuah bidang mendapatkan fokus saat jari diangkat, sedangkan gerakan menyeret di atasnya akan menggulir.

### Teks dan papan ketik

- **Teks:** bidang yang mendapat fokus diedit dengan kontrol bawaan platform di atas teks yang digambar toolkit: tanda sisip, pilihan beserta handel-nya, kaca pembesar, menu edit, dan papan ketik beserta sarannya berasal dari iOS atau Android. Bidang tetap berada di atas papan ketik. Bidang untuk kode sekali pakai, waktu, dan teks kaya tetap menggunakan pengeditan milik toolkit.
- **Papan ketik, mouse, dan trackpad:** papan ketik perangkat keras dapat mengakses konten, termasuk tombol panah, pintasan, dan semua fungsi lainnya. Trackpad atau mouse menggerakkan penunjuk sehingga elemen menampilkan status saat penunjuk berada di atasnya, dan pengguliran berfungsi seperti di desktop.

### Papan klip dan pengaturan sistem

- **Salin dan tempel** menggunakan papan klip sistem, termasuk format kaya yang disalin oleh toolkit. Seperti pada semua aplikasi, iOS meminta izin pengguna sebelum aplikasi menempelkan sesuatu yang disalin oleh aplikasi lain.
- **Bilah status** tampil gelap atau terang agar sesuai dengan warna halaman, kecuali jika aplikasi menetapkan gayanya.
- **Pengaturan:** konten mengikuti perubahan mode terang dan gelap, ukuran teks, pengurangan gerakan, kontras yang lebih tinggi, bahasa, dan wilayah; di Android, konten juga mengikuti format jam 24 jam dan warna aksen sistem.

### Aksesibilitas dan berkas

- **VoiceOver dan TalkBack** membacakan konten—teks, bidang, tombol, sakelar, penggeser, dan area gulir beserta statusnya—sesuai urutan baca, serta mengucapkan pengumumannya.
- **Berkas yang dijatuhkan**, misalnya dari Files di iPad atau dari sisi lain layar terbagi di Android, disalin ke folder aplikasi sendiri dan diteruskan ke konten sebagai berkas yang dijatuhkan.

### Siklus hidup dan batasan

- **Masuk dan keluar dari latar belakang:** tidak ada yang digambar saat aplikasi berada di latar belakang, dan aplikasi melanjutkan dari keadaan sebelumnya. Di Android, tombol Kembali mengirim aplikasi ke latar belakang, seperti tombol Beranda. Aplikasi iOS tidak ditutup.
- **Tidak ada efek** untuk ukuran dan posisi jendela, bilah judul, kursor, serta menu, dan hanya jendela pertama yang ditampilkan. Tampilan web sistem di dalam jendela FluidUI juga belum ditampilkan.
- **Tidak ada server agen di iOS:** `WAILS_FLUIDUI_MCP` tidak disajikan oleh aplikasi iOS, sehingga agen tidak dapat memeriksa atau mengendalikannya. Gunakan server tersebut di desktop dengan `main.go` yang sama.

## Gunakan satu main.go untuk ponsel dan desktop

Di ponsel, `runtime.GOOS` adalah `"ios"` atau `"android"`. Berkas yang hanya boleh dibangun untuk Mac memerlukan `//go:build darwin && !ios` karena `ios` dianggap sebagai `darwin`, sedangkan berkas yang hanya boleh dibangun untuk desktop Linux memerlukan `//go:build linux && !android` karena `android` dianggap sebagai `linux`.

### Dialog dan folder

Dialog penyimpanan berkas mengembalikan galat pada kedua platform, dan Android tidak dapat memilih folder. Sebagai gantinya, tulis ke penyimpanan aplikasi sendiri dan sediakan opsi untuk membagikan hasil yang Anda buat.

Berikutnya: [Galeri komponen](/experimental/fluidui/components/).
