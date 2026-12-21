---
title: "Melihat file"
description: "View adalah layar yang dideskripsikan dalam file JSON biasa, tersusun dari widget yang sama dengan FluidUI di Go, dan dapat berubah saat aplikasi berjalan."
slug: "experimental/constructor/views"
sourcePath: "experimental/constructor/views.md"
---

View adalah file biasa yang mendeskripsikan sebuah layar. File ini dikompilasi menjadi widget yang sama seperti yang digunakan dalam kode Go Anda, dan aplikasi yang sedang berjalan menggambarnya ulang saat file disimpan tanpa perlu kompilasi. Bagian ini menggunakan proyek yang Anda buat dengan Constructor.

@image{light="/assets/constructor/view-json-light.webp" dark="/assets/constructor/view-json-dark.webp" alt="preferences.view.json terbuka pada tahap Code di Constructor: JSON milik view, dengan file proyek di sampingnya" expand}

## File dalam proyek

Pelajari isi proyek. Berikut adalah file yang akan Anda gunakan:

| File | Fungsinya |
| --- | --- |
| `views/preferences.view.json` | Antarmuka |
| `views/preferences.go` | State dan aksi di baliknya |
| `main.go` | Memulai aplikasi dan membuka jendela |
| `AGENTS.md` | Petunjuk bagi agen AI yang mengerjakan proyek |

Semua hal lain di `views/` dibuat secara otomatis.

## Mengubahnya saat aplikasi berjalan

Biarkan aplikasi tetap berjalan. Buka `views/preferences.view.json` di editor Anda, temukan judulnya, lalu ubah teksnya:

```json
{ "id": "title", "type": "heading", "props": { "text": "Hello from a file", "level": 2 } }
```

Simpan. Jendela langsung diperbarui tanpa kompilasi, dan teks yang Anda masukkan ke dalam formulir tetap ada karena state berada di Go dan hanya view yang digambar ulang. Perubahan pada Go akan memulai ulang aplikasi, dan sebagian besar data yang disimpannya akan kembali, seperti yang dijelaskan dalam [Mempertahankan state setelah build ulang](/experimental/fluidui/rebuild-state/).

### Membuat kesalahan

Sekarang buat kesalahan: ubah `"heading"` menjadi `"headng"`, lalu simpan. Jendela tetap menampilkan versi valid terakhir dan menunjukkan letak kesalahannya. Perbaiki kesalahan tersebut, lalu simpan lagi.

Berikutnya: [Menghubungkan view ke Go](/experimental/constructor/go/).
