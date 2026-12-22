---
title: "Fitur eksperimental"
description: "Tempat untuk eksperimen Wails v3 yang masih dikembangkan — apa saja eksperimennya, mengapa eksperimen tersebut dibuat, dan cara memberikan masukan."
slug: "experimental"
sourcePath: "experimental/index.md"
---

@note{type="caution" title="Di sini ada eksperimen"}
Semua yang ada di bagian ini, sesuai definisinya, merupakan eksperimen. Sebagian besar fitur di sini bersifat opsional dan dinonaktifkan secara default. Semuanya dapat berubah bentuk, berganti nama, atau dihapus sepenuhnya di antara rilis. Jangan menggunakannya sebagai fondasi bagi komponen penting kecuali Anda siap menghadapi perubahan yang berulang.

@end

## Arti "Eksperimental"

Wails menyediakan eksperimen secara terbuka. Eksperimen adalah gagasan yang menurut kami cukup menjanjikan untuk Anda coba lebih awal — tetapi belum sepenuhnya kami tetapkan. Kami memublikasikannya *karena* ingin belajar dari penggunaan nyata sebelum memutuskan apakah eksperimen tersebut akan menjadi bagian permanen Wails yang didukung.

Artinya, beberapa hal berikut berlaku untuk semua yang ada di bagian ini:

- **Fitur ini bersifat opsional.** Eksperimen tidak pernah mengubah perilaku default `wails3`. Anda mengaktifkannya secara sengaja (biasanya dengan variabel lingkungan atau flag build), dan jika dinonaktifkan, tidak ada yang berubah dalam alur kerja Anda saat ini. Anda dapat memilih untuk menggunakan FluidUI dengan membuat proyek dari templat FluidUI atau menggunakan `WAILS_EXP_FLUIDUI=1`. Constructor merupakan pengecualian: `wails3 constructor` berfungsi tanpa keduanya, dan menjalankannya berarti memilih untuk menggunakannya. Lihat [Aktifkan](/experimental/fluidui/#turn-it-on).
- **Fitur ini mungkin tidak dipertahankan.** Beberapa eksperimen berkembang menjadi fitur stabil. Eksperimen lainnya dirombak hingga tidak lagi menyerupai bentuk awalnya atau dihentikan. Kami lebih memilih mencoba berbagai hal secara terbuka dan belajar dengan cepat daripada hanya merilis hal yang sudah kami yakini.
- **API-nya belum dibekukan.** Nama, flag, nilai default, dan perilaku dapat berubah di antara rilis selagi bentuk eksperimen disempurnakan. Catatan rilis akan menjelaskan perubahan tersebut, tetapi jangan mengharapkan jaminan stabilitas yang dimiliki fitur stabil.

## Kami menginginkan masukan Anda

Inilah bagian yang penting. Kelanjutan eksperimen bergantung pada masukan dari orang-orang yang benar-benar menggunakannya. Jika Anda mencoba salah satunya, kami sungguh ingin mengetahui:

- Apakah eksperimen tersebut berfungsi untuk proyek Anda? Di bagian mana eksperimen tersebut gagal?
- Apakah eksperimen tersebut lebih cepat / lebih jelas / lebih nyaman — atau tidak sepadan dengan upaya untuk beralih?
- Apa yang harus dipenuhi agar Anda menggunakannya secara default?

Masukan yang paling berguna bersifat konkret: apa yang Anda jalankan, apa yang Anda harapkan, dan apa yang benar-benar terjadi. Setiap eksperimen memiliki utas tersendiri dalam kategori **Eksperimen** di GitHub Discussions.

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="Diskusi Eksperimen" href="https://github.com/wailsapp/wails/discussions/categories/experiments" description="Temukan utas untuk eksperimen yang Anda gunakan, lalu beri tahu kami hasilnya, apa yang bermasalah, atau apa yang masih kurang."}
@end

## Eksperimen saat ini

@container{display="grid" columns="2" gap="1rem"}
@linkcard{title="FluidUI" href="/experimental/fluidui/" description="Buat aplikasi desktop native dalam Go tanpa frontend web. Antarmukanya berupa satu file Go yang dirender oleh GPU serta dapat dilihat dan dikendalikan oleh agen AI."}
@linkcard{title="Constructor" href="/experimental/constructor/" description="Atur tata letak tampilan secara visual, hubungkan tampilan tersebut ke Go, lalu build dan kemas aplikasi dengan toolkit FluidUI."}
@linkcard{title="Wake" href="/experimental/wake/" description="Coba sistem build YAML native: buat dan konfigurasikan proyek dalam satu wizard, build dan kemas proyek tersebut, atau tinjau migrasi satu arah dari Taskfile."}
@linkcard{title="Build tanpa CGO" href="/experimental/purego/" description="Build aplikasi macOS dan Linux dengan CGO_ENABLED=0: tanpa toolchain C, serta dapat melakukan kompilasi silang tanpa Docker. Aktifkan dengan WAILS_PUREGO=1 atau tag build purego."}
@end
