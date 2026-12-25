---
title: "Kebijakan Rilis"
description: "Cara Wails v3 menetapkan versi rilis nightly dan rilis dua mingguannya, cara maintainer membuat rilis tersebut, dan alasan pengguna sebaiknya mengunci versi."
slug: "contributing/release-policy"
sourcePath: "contributing/release-policy.md"
---

## Ringkasan model dalam satu tabel

Wails v3 merilis berdasarkan **jadwal, bukan fitur**. Setelah versi dasar `v3.0.0`:

| Rilis | Tag | Frekuensi | Rilis GitHub | npm `@wailsio/runtime` |
| --- | --- | --- | --- | --- |
| Nightly | `v3.<next>.0-nightly.<YYYYMMDD>` (tanggal UTC; `.N` ditambahkan jika dijalankan ulang pada hari yang sama) | otomatis, setiap hari, hanya ketika PR yang digabungkan dalam rentang rilis yang diuji menghasilkan catatan yang terlihat oleh pengguna | prarilis, **bukan** Latest | versi yang sama tanpa `v`, dist-tag `nightly` |
| Dua mingguan | `v3.<next>.0` | otomatis, hari Minggu setiap dua minggu sekali 20:00 Australia/Sydney **(hari belum dipastikan)** | rilis normal, Latest | versi yang sama, dist-tag `latest` |
| Hotfix | `v3.<current>.<N>`, `N > 0` | jarang, manual | rilis normal, Terbaru | versi yang sama, dist-tag `latest` |
| Mayor | `v4.0.0` | hanya untuk perubahan yang merusak kompatibilitas | rilis normal | `latest` |

`<next>` adalah versi minor v3 tertinggi yang **telah dirilis**, ditambah satu. Nightly adalah pratinjau **rilis dua mingguan berikutnya**. Karena itu, basisnya adalah tag rilis tertinggi (pra-rilis diabaikan): setelah hotfix `v3.1.1`, nightly berikutnya tetap `v3.2.0-nightly.*`. Nightly harus memakai versi yang lebih tinggi karena pra-rilis diurutkan di bawah rilisnya sendiri: `v3.0.0-nightly.<date>` akan diurutkan sebelum `v3.0.0`.

**Kenaikan versi minor bukan tonggak fitur.** `v3.4.0` berarti "rilis dua mingguan setelah `v3.3.0`". Untuk melihat apa yang berubah, baca catatan rilis, bukan nomor versinya.

Kebijakan dipilih berdasarkan **bentuk** versi: akhiran `-nightly.` menunjukkan nightly; akhiran lainnya (`-alpha`, `-beta`, `-rc`) menunjukkan build lama sebelum GA; tanpa akhiran berarti rilis.

### Versi yang selalu selaras

CLI, modul Go, dan paket npm `@wailsio/runtime` menggunakan **versi yang sama**, yang diambil dari `v3/internal/version/version.txt` (`3.2.0-nightly.20261102` di npm untuk tag `v3.2.0-nightly.20261102`). Proyek yang dibuat dengan `wails3 init` menyematkan `@wailsio/runtime` ke versi CLI itu sendiri; build pengembangan CLI menggunakan `latest` sebagai nilai fallback.

## Contoh lengkap

| Tanggal | Peristiwa | Tag | `go install ...@latest` di-resolve menjadi |
| --- | --- | --- | --- |
| Min 25 Okt | GA, rilis manual | `v3.0.0` | `v3.0.0` |
| Sen 26–Sab 31 Okt | nightly | `v3.1.0-nightly.20261026` ... `v3.1.0-nightly.20261031` | `v3.0.0` |
| Min 1 Nov 20:00 waktu Sydney | rilis minor | `v3.1.0` | `v3.1.0` |
| Sen 2 Nov | nightly (pratinjau rilis dua mingguan berikutnya) | `v3.2.0-nightly.20261102` | `v3.1.0` |
| Rab 4 Nov | hotfix, manual, dari cabang rilis | `v3.1.1` | `v3.1.1` |
| Min 6 Des 20:00 Sydney | dua mingguan (yang pertama, pada `FORTNIGHTLY_ANCHOR_SYDNEY`) | `v3.2.0` | `v3.2.0` |
| Min 13 Des | minggu jeda: tidak ada rilis dua mingguan, rilis nightly tetap berjalan | | `v3.2.0` |
| Min 20 Des 20:00 Sydney | dua mingguan | `v3.3.0` | `v3.3.0` |

Rilis dua mingguan selalu diurutkan di atas semua nightly dengan nomor yang sama, dan nightly tidak pernah menjadi `@latest`.

## Yang dijalankan pengguna

| Tujuan | Perintah |
| --- | --- |
| Rilis terbaru (dua mingguan atau hotfix) | `go install github.com/wailsapp/wails/v3/cmd/wails3@latest` atau `wails3 update cli` |
| **Dapat direproduksi (disarankan)** | sematkan tag tertentu: `v3.1.0` di `go.mod`, CI, dan dokumentasi |
| Nightly tertentu | tag persisnya (`@v3.2.0-nightly.20261102`), atau `wails3 update cli -nightly` |
| Build terbaru dari jenis apa pun | `wails3 update cli -pre` |
| Paket npm runtime | `@wailsio/runtime` (`latest` = dua mingguan/hotfix, `nightly` = nightly) |

Alasan mekanisme ini berfungsi: Go me-resolve `@latest` ke tag tertinggi **tanpa akhiran prarilis** dan hanya mempertimbangkan prarilis jika tidak ada rilis. Kotak centang "pre-release" di GitHub tidak terlihat oleh proksi Go. Karena itu, nightly menggunakan akhiran prarilis semver, bukan mengandalkan kotak centang tersebut. Selalu sematkan versi tertentu dalam produksi.

## Cabang

| Cabang | Tujuan |
| --- | --- |
| `master` | Pengembangan dan nightly. |
| `releases/**` | Cabang berumur pendek untuk rilis satu kali: GA `v3.0.0` dan hotfix. Memerlukan CI yang sama dengan `master`. |

Rilis dua mingguan dibuat dari `master`, tetapi **bukan dari ujungnya**: workflow memilih commit terbaru sejak rilis dua mingguan sebelumnya yang semua pemeriksaan wajibnya (`v3 Build Results`, `Run Go Tests`, `Bundled runtime matches source`) lulus, lalu memberi tag tepat pada commit tersebut. Jika tidak ada commit yang hijau, tidak ada yang dirilis. Nightly dibuat dari `master` dan hanya menampilkan peringatan ketika HEAD tidak hijau.

## Cara membuat rilis

Hak rilis hanya dimiliki oleh Pemimpin proyek (lihat dokumen tata kelola). Kontributor tidak pernah membuat tag atau menerbitkan rilis; mereka menjelaskan perubahan yang terlihat oleh pengguna dalam judul PR atau bagian deskripsi `## Release notes`. Otomatisasi rilis menghasilkan catatan dari PR yang digabungkan dalam rentang commit yang diuji secara tepat; `v3/UNRELEASED_CHANGELOG.md` telah dihapus.

Semuanya dijalankan dari **Nightly + Fortnightly Release v3** (`.github/workflows/nightly-release-v3.yml`):

- **Nightly (otomatis)** pada pukul 15:00 UTC. Dilewati jika changelog yang belum dirilis kosong.
- **Dua mingguan (otomatis)** pada pukul 20:00 waktu Sydney, setiap dua minggu sekali pada hari Minggu. Cron GitHub hanya mendukung UTC dan tidak dapat menyatakan "setiap dua minggu sekali". Karena itu, dua cron (09:00 dan 10:00 UTC) berjalan setiap hari Minggu. Sebuah job penjaga hanya melanjutkan jika waktu di Sydney menunjukkan pukul 20:00 (dengan memperhitungkan DST) dan hari Minggu itu berjarak tepat kelipatan dua minggu dari `FORTNIGHTLY_ANCHOR_SYDNEY` (6 Desember 2026). Rilis dua mingguan harus lolos gerbang rilis. Rilis ini memilih commit hijau terbaru, menaikkan versi minor, lalu memberi tag pada commit tersebut tanpa mengubah changelog. Setelah itu, rilis ini hanya memperbarui bidang versi di `master` (`version.txt` dan versi paket runtime). Dengan begitu, pembaruan dependensi dan lockfile yang di-merge setelah commit terpilih tetap dipertahankan. npm memublikasikan dari tag, bukan dari `master`.
- **Manual.** Jalankan alur kerja dengan `channel`, `dry_run` (aktif secara default), dan jika perlu `release_version`. Dry run menampilkan versi, jenis, flag GitHub, dist-tag npm, dan catatan tanpa mengubah apa pun di GitHub atau npm.
- **GA atau hotfix.** Tetapkan `release_version` (`v3.0.0`, `v3.1.1`). Hotfix untuk lini versi lama juga dapat menetapkan `ref: releases/...`; commit rilisnya di-cherry-pick kembali ke `master`.
- **`release_version` dari `master`.** Atur juga `channel: fortnightly`. Versi menentukan jenis rilis beserta flag GitHub dan npm-nya, tetapi channel menentukan cara rilis dipublikasikan: `fortnightly` memberi tag pada commit yang telah diuji, lalu menyinkronkan kolom versi ke `master`; `nightly`, yang merupakan default, terlebih dahulu melakukan push commit kenaikan versi ke `master` dan memberi tag pada commit tersebut.

Uji coba lokal (dry run): `cd v3/tasks/release && go run release.go --dry-run --channel fortnightly`; `go run release.go --print-policy v3.2.0-nightly.20261102` menampilkan flag yang diturunkan.

### Mekanisme pengaman

- Versi otomatis harus benar-benar lebih tinggi (berdasarkan urutan semver, prarilis < rilis) daripada setiap tag yang sudah ada; jika tidak, alat akan menolaknya.
- Hanya satu tugas rilis yang dapat berjalan pada satu waktu (grup konkurensi bersama).
- Publikasi npm dipicu oleh **tag** rilis dan membangun commit yang diberi tag tersebut.
- Dry run berhenti sebelum commit, push, atau tag apa pun, sehingga tidak dapat menunjukkan apakah push dari live run akan diterima.

**Push ke `master`.** `master` hanya menerima perubahan melalui merge queue, sehingga setiap push yang dilakukan workflow ke sana ditolak:

- Pada `nightly`, push dilakukan sebelum pembuatan tag, sehingga run gagal setelah CI-nya tanpa ada tag yang dibuat. Ini juga berlaku untuk nightly otomatis.
- Pada `fortnightly`, push merupakan langkah terakhir, setelah tag dan rilis GitHub. Sebagai gantinya, masukkan sinkronisasi versi melalui pull request: jalankan perintah dari langkah "Sync release commit back to master" pada workflow di sebuah branch yang dibuat dari `master`, lalu buat commit dengan pesan `chore(v3): sync version to vX.Y.0`.

Selama alur kerja belum dapat memperbarui `master` melalui antrean merge, tidak ada nightly yang dapat dipublikasikan, baik otomatis maupun manual. Rilis manual dari `master` yang menetapkan `release_version` harus menggunakan `channel: fortnightly`. Tanpa `release_version`, `fortnightly` menaikkan sendiri versi minor, jadi jangan gunakan itu sebagai pengganti nightly.

## Gerbang rilis

**Rilis dua mingguan** (tidak pernah rilis nightly) menolak membuat tag selama masih ada salah satu dari hal berikut:

1. issue atau pull request terbuka yang diberi label `P0` atau `release-blocker`;
2. issue terbuka berlabel `regression` yang dibuat sejak rilis dua mingguan terakhir;
3. peringatan Dependabot terbuka dengan tingkat keparahan kritis atau tinggi, peringatan pemindaian kode terbuka dengan tingkat keparahan kritis atau tinggi, dan setiap peringatan pemindaian rahasia yang masih terbuka, **hanya untuk kode yang didistribusikan**. Peringatan yang hanya berada di bawah `v2/internal/staticanalysis/test/` (fixture analisis statis), `v3/examples/`, `v2/examples/`, `website/`, `docs/`, `.github/`, atau direktori `examples/` mana pun akan diabaikan (`SHIPPED_ALERT_IGNORE` dalam `v3/tasks/releasegate/main.go`, **pemilik harus meninjau**);
4. advisori keamanan repositori yang masih berstatus `triage`.

**Siapa yang dapat menetapkan pemblokir.** Sebuah label hanya diperhitungkan jika peristiwa `labeled` terbarunya (tanpa `unlabeled` setelahnya) dilakukan oleh anggota tim `wailsapp/maintainers` atau kolaborator dengan izin `maintain`/`admin`. Label yang sama jika diterapkan oleh pihak lain akan diabaikan dan dicatat dalam log, sehingga pihak luar tidak dapat memblokir atau membuka blokir rilis. Label `high-priority` yang diterapkan secara otomatis sengaja **tidak** digunakan. Akun bot seperti `taliesin-ai` lolos daftar izin jika memiliki `maintain`; hal ini memang disengaja, dan agen triase dapat menerapkan label pemblokir dengan bukti.

**Perilaku saat gagal.** Gate ini gagal dalam keadaan **tertutup**: jika API peringatan atau allowlist tidak dapat dibaca, rilis dua mingguan dihentikan. Saat gagal, gate tidak membuat tag apa pun, menulis daftarnya (beserta tautan) ke ringkasan job, dan memperbarui komentar pada satu-satunya issue "Fortnightly release status" jika variabel repositori `FORTNIGHTLY_STATUS_ISSUE` telah disetel.

**Penyiapan yang harus dilakukan pemilik di GitHub** (tidak ada yang dibuat secara otomatis): buat label `P0`, `release-blocker`, dan `regression`; buat issue "Fortnightly release status" lalu setel `FORTNIGHTLY_STATUS_ISSUE` ke nomor issue tersebut; berikan `WAILS_REPO_TOKEN` akses baca ke Issues, Pull requests, Administration (izin kolaborator), Dependabot alerts, Code scanning alerts, Secret scanning alerts, Repository security advisories, dan Members organisasi, ditambah akses tulis Issues untuk komentar status. `GITHUB_TOKEN` bawaan tidak dapat membaca semua ini.

**Pengabaian.** `override_reason` (input workflow-dispatch) melewati gerbang. Alasan, pelaku, dan setiap pemblokir yang dilewati dituliskan ke ringkasan dan issue status. Hanya Lead rilis yang boleh menggunakannya. GitHub tidak dapat membatasi input hanya untuk satu orang, jadi jalankan tugas rilis dalam environment dengan peninjau wajib (disarankan), agar pengabaian memerlukan persetujuan eksplisit.

## Terkait

- [Pengujian & Integrasi Berkelanjutan](/contributing/testing-ci/)
- [Triase Pengelola](/contributing/maintainer-triage/)
