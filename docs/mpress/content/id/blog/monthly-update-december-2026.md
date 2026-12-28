---
title: "Pembaruan bulanan: Desember 2026"
description: "Rilis minor beralih ke jadwal dua mingguan, UI yang dirender GPU sedang dalam pengujian, dan Wails v2 memasuki masa pemeliharaan."
authors: ["leaanthony"]
tags: ["wails", "v3", "v2", "update"]
date: "2026-12-02"
slug: "blog/monthly-update-december-2026"
image: "/assets/blog-images/christmas-2026.webp"
sourcePath: "blog/monthly-update-december-2026.md"
---

@image{src="/assets/blog-images/christmas-2026.webp" alt="Logo Wails mengenakan topi Santa, di antara kabin musim dingin bersalju dengan manusia salju dan pantai Australia saat matahari terbenam dengan panggangan barbekyu." expand}

Selamat datang di pembaruan bulanan Wails yang pertama. Setiap bulan kami akan membagikan perubahan dalam cara kami merilis Wails, hal yang sedang kami kerjakan, dan apa pun yang perlu Anda rencanakan.

## Rilis minor beralih ke jadwal dua mingguan

Saat merilis v3.0.0, kami berencana merilis versi minor baru setiap minggu. Kenyataannya, hal itu tidak terjadi: v3.1.0 dirilis pada 1 November, dan sejak itu belum ada rilis minor lain.

Sebulan adalah waktu yang lama untuk menunggu rilis non-nightly. Perbaikan dan fitur terus masuk ke nightly, tetapi jika Anda mengunci ke rilis stabil, Anda belum mendapatkannya.

Karena itu, kami mengubah jadwalnya. **Mulai sekarang, rilis minor akan dirilis setiap dua minggu.** Kami sanggup mempertahankan jadwal dua mingguan, dan jadwal ini tetap menghadirkan perubahan kepada Anda jauh lebih cepat daripada selama ini.

Selain itu, tidak ada yang berubah:

- **Nightly** tetap berjalan seperti sebelumnya, bagi siapa pun yang menginginkan perubahan terbaru segera setelah masuk.
- **Hotfix** tetap dirilis sebagai rilis patch ketika ada hal mendesak yang perlu diperbaiki.
- **`@latest`** tetap mengarah ke rilis stabil terbaru, dan kami tetap menyarankan Anda mengunci versi yang persis di lingkungan produksi.

Lihat [kebijakan rilis](/contributing/release-policy/) untuk mengetahui cara kerja versi, tag, dan kanal.

## UI yang dirender GPU sedang dalam pengujian

Kami sedang membangun toolkit UI yang dirender GPU untuk Wails, dan sekelompok kecil penguji awal kini sedang mencobanya. Sejauh ini, hasilnya terlihat bagus.

Toolkit ini memungkinkan Anda membangun aplikasi desktop native sepenuhnya dengan Go, tanpa frontend web. Anda menulis antarmuka dengan Go, dan GPU menggambarnya di dalam jendela Wails. Service, event, dan bagian Wails lainnya bekerja seperti saat ini.

Berikut `wails3 setup` yang dibangun ulang dengan toolkit ini. Langkah, teks, dan perilakunya sama dengan wizard web, tetapi digambar secara native:

@image{light="/assets/screenshots/fluidui/setup-welcome-light.png" dark="/assets/screenshots/fluidui/setup-welcome-dark.png" alt="Langkah Welcome pada wizard penyiapan wails3 yang digambar oleh toolkit FluidUI, dengan logo Wails, tombol Let's Start, dan bilah samping yang mencantumkan tujuh tahap penyiapan." expand}

*API-nya sangat fleksibel sehingga Anda dapat membuat aplikasi GPU terlihat persis seperti aplikasi web Anda.*

### Dibangun dengan Go

- **Tanpa kompiler C di Windows atau Linux.** Aplikasi dibangun dengan CGO dinonaktifkan. Panggilan ke API grafis platform dilakukan melalui purego, dan shaping teks dilakukan di Go.
- **Grafis native di setiap platform.** Metal di macOS, Direct3D 11 di Windows, dan OpenGL melalui GTK 4 di Linux. Jendela GPU tidak membuat webview.
- **Go menjalankan antarmuka.** Tata letak, input, dan animasi berjalan di Go. GPU menggambar bentuk, bayangan, clipping, dan transparansi, dan hanya bagian jendela yang berubah yang digambar ulang.

### Isi toolkit

- **Komponen.** Port dari seluruh 64 keluarga komponen dalam katalog shadcn/ui, mulai dari tombol dan formulir hingga grafik, tabel data, bilah samping, dan drawer. Tema terang dan gelap tersedia secara bawaan.
- **Tata letak.** Mesin tata letak flexbox dan grid, dengan formulir responsif dan perataan baseline teks.
- **Konten kaya.** Penyuntingan teks, penyorotan sintaksis, 1,866 ikon Lucide, peta, kanvas alur kerja, pemutaran video, dan penampil PDF.
- **Gerak.** Spring, keyframe, timeline, animasi berbasis gestur, dan 97 preset animasi siap pakai.
- **Jendela native.** Bilah samping tembus pandang menggunakan efek kaca buram di macOS dan Mica di Windows 11. Di Linux, desktop memburamkannya jika compositor mendukungnya.

### Perkakas pendukungnya

- **Templat.** Enam tata letak aplikasi sebagai titik awal: bilah samping tembus pandang, aplikasi tray, navbar di atas bilah samping, daftar di samping detailnya, penyiapan langkah demi langkah, dan peluncur perintah.
- **Inspektur langsung.** Pilih elemen apa pun di aplikasi yang sedang berjalan untuk melihat tata letaknya, lokasi pembuatannya dalam kode Anda, dan masalah aksesibilitas umum, lalu sunting propertinya secara langsung.
- **State dipertahankan di antara build ulang.** Simpan file Go di bawah `wails3 dev`, dan aplikasi yang dibangun ulang akan terbuka dengan nilai, tab, posisi gulir, dan kursor yang sama.
- **Tangkapan layar tanpa jendela.** `wails3 shot` menggambar aplikasi langsung ke sebuah gambar. Tangkapan layar wizard penyiapan di atas dibuat dengan cara yang sama.
- **Dibuat untuk agen AI.** Melalui MCP, agen dapat membuat proyek, menambahkan komponen, mengambil tangkapan layar, dan mengendalikan aplikasi dengan input mouse dan keyboard virtual.
- **Porting aplikasi yang sudah ada.** Sebuah skill Claude Code melakukan porting frontend web Wails v3 (React, Vue, Svelte, atau JavaScript biasa) ke jendela native. Service Go Anda tetap seperti adanya.

Ini masih pratinjau awal. Format file dapat berubah, dan dukungan untuk ponsel dan tablet masih dalam tahap awal. Kami akan membagikan informasi lebih lanjut setelah toolkit ini siap untuk Anda coba.

## Wails v2 dalam mode pemeliharaan

Saat merilis v3.0.0, kami menyatakan bahwa v2 tidak akan dihentikan dan akan terus menerima pembaruan kritis. Berikut arti persisnya mulai sekarang:

- **Tidak ada fitur baru.** Kami tidak akan menambahkan fitur ke v2, dan pull request fitur baru tidak akan diterima. Fitur baru ditujukan untuk v3. Pull request fitur yang dibuka sebelum rilis v3.0.0 pada 26 Oktober 2026 tetap akan ditinjau untuk v2.
- **Perbaikan bug hingga 26 April 2027.** Kami akan terus memperbaiki bug dan menerima pull request perbaikan bug untuk v2 selama enam bulan setelah rilis v3.0.0, hingga 26 April 2027.
- **Pembaruan keamanan tetap berlanjut.** Kami akan terus merilis perbaikan keamanan untuk v2.

Jika Anda masih menggunakan v2, sekarang saat yang tepat untuk merencanakan perpindahan Anda. [Panduan migrasi v3](/migration/v2-to-v3/) membahas perubahannya, dan Anda dapat mengajukan pertanyaan di [Discord](https://discord.gg/JDdSxwjhGf) atau [GitHub Discussions](https://github.com/wailsapp/wails/discussions).

Terima kasih telah membangun dengan Wails. Sampai jumpa bulan depan!

Selamat Natal bagi semua yang merayakannya!
