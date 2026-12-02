---
title: "Pembaruan bulanan: Desember 2026"
description: "Rilis minor beralih ke jadwal dua mingguan, UI yang dirender GPU sedang diuji, dan Wails v2 memasuki masa pemeliharaan."
authors: ["leaanthony"]
tags: ["wails", "v3", "v2", "update"]
date: "2026-12-02"
slug: "blog/monthly-update-december-2026"
sourcePath: "blog/monthly-update-december-2026.md"
---

Selamat datang di pembaruan bulanan Wails yang pertama. Setiap bulan kami akan membagikan perubahan dalam cara kami merilis Wails, apa yang sedang kami kerjakan, dan hal-hal yang perlu Anda rencanakan.

## Rilis minor beralih ke jadwal dua mingguan

Saat merilis v3.0.0, kami berencana merilis versi minor baru setiap minggu. Kenyataannya, hal itu tidak terjadi: v3.1.0 dirilis pada 1 November, dan sejak itu belum ada rilis minor lain.

Satu bulan adalah waktu yang lama untuk menunggu rilis non-nightly. Perbaikan dan fitur terus masuk ke nightly, tetapi jika Anda mematok versi ke rilis stabil, Anda belum mendapatkannya.

Karena itu, kami mengubah jadwalnya. **Rilis minor kini akan dirilis setiap dua minggu.** Jadwal dua mingguan adalah jadwal yang dapat kami pertahankan, dan perubahan tetap sampai kepada Anda jauh lebih cepat daripada selama ini.

Selain itu, tidak ada yang berubah:

- **Nightly** tetap berjalan seperti sebelumnya, bagi siapa pun yang menginginkan perubahan terbaru segera setelah perubahan tersebut masuk.
- **Hotfix** tetap dirilis sebagai rilis patch ketika ada sesuatu yang mendesak untuk diperbaiki.
- **`@latest`** tetap mengarah ke rilis stabil terbaru, dan kami tetap menyarankan untuk mematok versi yang tepat di lingkungan produksi.

Lihat [kebijakan rilis](/contributing/release-policy/) untuk mengetahui cara kerja versi, tag, dan kanal.

## UI yang dirender GPU sedang diuji

Kami telah mengembangkan UI yang dirender GPU untuk Wails, dan kini UI tersebut sedang diuji. Hasil awalnya terlihat menjanjikan. Kami akan membagikan informasi lebih lanjut setelah UI ini siap untuk Anda coba.

## Wails v2 dalam mode pemeliharaan

Saat merilis v3.0.0, kami menyatakan bahwa v2 tidak akan dihentikan dan akan terus menerima pembaruan penting. Berikut arti pastinya mulai sekarang:

- **Tidak ada fitur baru.** Kami tidak akan menambahkan fitur ke v2, dan pull request untuk fitur baru tidak akan diterima. Fitur baru ditujukan untuk v3. Pull request fitur yang dibuka sebelum rilis v3.0.0 pada 26 Oktober 2026 akan tetap ditinjau untuk v2.
- **Perbaikan bug hingga 28 Februari 2027.** Kami akan terus memperbaiki bug dan menerima pull request perbaikan bug untuk v2 hingga akhir Februari 2027.
- **Pembaruan keamanan tetap berlanjut.** Kami akan terus merilis perbaikan keamanan untuk v2.

Jika Anda masih menggunakan v2, sekarang saat yang tepat untuk merencanakan migrasi Anda. [Panduan migrasi v3](/migration/v2-to-v3/) membahas perubahannya, dan Anda dapat mengajukan pertanyaan di [Discord](https://discord.gg/JDdSxwjhGf) atau [GitHub Discussions](https://github.com/wailsapp/wails/discussions).

Terima kasih telah membangun aplikasi dengan Wails. Sampai jumpa bulan depan!
