---
title: "Juggler"
description: "GUI untuk agen coding lokal dan jarak jauh"
slug: "community/showcase/juggler"
sourcePath: "community/showcase/juggler.md"
---

![Tangkapan layar Juggler](/assets/showcase-images/juggler.webp)

[Juggler](https://juggler.studio) adalah agen coding dengan Git, terminal, dan pratinjau langsung di samping percakapan. Juggler berjalan di laptop Anda atau di mesin Linux tanpa layar. Juggler dibangun dengan Wails v3 untuk macOS, Windows, dan Linux, dan menggunakan banyak hal yang ditawarkan Wails:

- **Banyak jendela dalam satu proses.** Setiap jendela adalah tampilan tanpa bingkai dari server agen lokal atau jarak jauh. Juggler mengatur geometrinya di beberapa layar, beserta zoom dan penyerahan ke satu instans.
- **Integrasi native.** Juggler menggunakan menu aplikasi dan pintasan keyboard, dialog file, penjatuhan file native yang dapat diaktifkan dan dinonaktifkan saat runtime, serta pembaru mandiri.
- **Webview tanpa jendela.** Server agen adalah aplikasi latar belakang tanpa jendela, dan alat-alatnya berjalan di webview tersembunyi yang tetap aktif saat disembunyikan.
- **Pengujian di webview Wails.** Rangkaian pengujian browser berjalan di kumpulan webview Wails di luar layar pada ketiga platform.

Fitur yang dibutuhkan Juggler tetapi belum dimiliki Wails ditawarkan ke upstream sebagai proposal dan pull request.

[Situs web](https://juggler.studio) | [Lihat di GitHub](https://github.com/juggler-ai/juggler)
