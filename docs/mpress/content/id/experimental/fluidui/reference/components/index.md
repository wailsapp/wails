---
title: "Komponen"
description: "Setiap komponen FluidUI, lengkap dengan gambar, contoh, dan API-nya."
slug: "experimental/fluidui/reference/components"
sourcePath: "experimental/fluidui/reference/components/index.md"
---

Setiap komponen tersedia dalam paket `github.com/wailsapp/wails/v3/pkg/fluidui` dan tampil dengan baik di setiap tema. Setiap halaman menampilkan komponen yang sedang berjalan, kode Go yang membuatnya, dan API-nya. Untuk melihat semuanya sekaligus, buat [galeri komponen](/experimental/fluidui/components/).

## Tindakan

@cards{cols="3"}
[Tombol](/experimental/fluidui/reference/components/button/)
![Tujuh tombol: Default, Sekunder, Garis Luar, Transparan, Destruktif, Tautan yang ditampilkan sebagai teks berwarna, dan tombol Nonaktif yang diredupkan; diikuti satu baris tombol berikon dan satu baris teks yang menyatakan berapa kali salah satu tombol ditekan](/assets/fluidui/reference/button-dark.webp?theme=dark)
![Tujuh tombol: Default, Sekunder, Garis Luar, Transparan, Destruktif, Tautan yang ditampilkan sebagai teks berwarna, dan tombol Nonaktif yang diredupkan; diikuti satu baris tombol berikon dan satu baris teks yang menyatakan berapa kali salah satu tombol ditekan](/assets/fluidui/reference/button-light.webp?theme=light)
---
[Grup tombol](/experimental/fluidui/reference/components/button-group/)
![Satu baris menyatu berisi tiga tombol sekunder, Daftar, Kisi, dan Papan, dengan pemisah tipis; grup menyatu kedua yang memuat label Zum dan dua tombol yang hanya berisi ikon; serta satu baris teks bertuliskan Pilih tata letak](/assets/fluidui/reference/button-group-dark.webp?theme=dark)
![Satu baris menyatu berisi tiga tombol sekunder, Daftar, Kisi, dan Papan, dengan pemisah tipis; grup menyatu kedua yang memuat label Zum dan dua tombol yang hanya berisi ikon; serta satu baris teks bertuliskan Pilih tata letak](/assets/fluidui/reference/button-group-light.webp?theme=light)
---
[Tombol alih](/experimental/fluidui/reference/components/toggle/)
![Tiga tombol alih bergaris luar dalam satu baris: Tebal, Miring (ditekan), dan Garis Bawah yang hanya berisi ikon; di atas satu baris teks bertuliskan Tebal dinonaktifkan](/assets/fluidui/reference/toggle-dark.webp?theme=dark)
![Tiga tombol alih bergaris luar dalam satu baris: Tebal, Miring (ditekan), dan Garis Bawah yang hanya berisi ikon; di atas satu baris teks bertuliskan Tebal dinonaktifkan](/assets/fluidui/reference/toggle-light.webp?theme=light)
---
[Grup tombol alih](/experimental/fluidui/reference/components/toggle-group/)
![Satu baris menyatu berisi tiga tombol alih bergaris luar dengan ikon: Kiri (ditekan dan diberi rona), Tengah, dan Kanan; di atas baris teks Perataan: kiri; serta baris kedua berisi Tebal, Miring, dan Garis Bawah, dengan Tebal dan Miring dalam keadaan ditekan](/assets/fluidui/reference/toggle-group-dark.webp?theme=dark)
![Satu baris menyatu berisi tiga tombol alih bergaris luar dengan ikon: Kiri (ditekan dan diberi rona), Tengah, dan Kanan; di atas baris teks Perataan: kiri; serta baris kedua berisi Tebal, Miring, dan Garis Bawah, dengan Tebal dan Miring dalam keadaan ditekan](/assets/fluidui/reference/toggle-group-light.webp?theme=light)
---
[Tahan untuk mengonfirmasi](/experimental/fluidui/reference/components/hold-to-confirm/)
![Tombol merah Hapus proyek di atas satu baris teks bertuliskan Tekan dan tahan untuk menghapus](/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark)
![Tombol merah Hapus proyek di atas satu baris teks bertuliskan Tekan dan tahan untuk menghapus](/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light)
@end

## Formulir

@cards{cols="3"}
[Input](/experimental/fluidui/reference/components/input/)
![Input teks berlabel Nama Anda dengan placeholder Ada Lovelace, baris sapaan di bawahnya, serta input berlabel Email yang berisi ada@example dan diberi garis luar merah untuk menandakan bahwa nilainya tidak valid](/assets/fluidui/reference/input-dark.webp?theme=dark)
![Input teks berlabel Nama Anda dengan placeholder Ada Lovelace, baris sapaan di bawahnya, serta input berlabel Email yang berisi ada@example dan diberi garis luar merah untuk menandakan bahwa nilainya tidak valid](/assets/fluidui/reference/input-light.webp?theme=light)
---
[Label](/experimental/fluidui/reference/components/label/)
![Label Alamat email di atas input teks kosong dengan placeholder name@example.com](/assets/fluidui/reference/label-dark.webp?theme=dark)
![Label Alamat email di atas input teks kosong dengan placeholder name@example.com](/assets/fluidui/reference/label-light.webp?theme=light)
---
[Bidang](/experimental/fluidui/reference/components/field/)
![Tiga bidang: Email dengan tanda bintang wajib, input, dan deskripsi di bawahnya; Nama pengguna dengan input bergaris luar merah dan pesan merah di bawahnya; serta Notifikasi dengan tombol alih di samping labelnya](/assets/fluidui/reference/field-dark.webp?theme=dark)
![Tiga bidang: Email dengan tanda bintang wajib, input, dan deskripsi di bawahnya; Nama pengguna dengan input bergaris luar merah dan pesan merah di bawahnya; serta Notifikasi dengan tombol alih di samping labelnya](/assets/fluidui/reference/field-light.webp?theme=light)
---
[Area teks](/experimental/fluidui/reference/components/textarea/)
![Area teks berlabel Pesan dengan teks placeholder dan sudut untuk mengubah ukuran, serta satu baris teks di bawahnya yang menyatakan 0 karakter](/assets/fluidui/reference/textarea-dark.webp?theme=dark)
![Area teks berlabel Pesan dengan teks placeholder dan sudut untuk mengubah ukuran, serta satu baris teks di bawahnya yang menyatakan 0 karakter](/assets/fluidui/reference/textarea-light.webp?theme=light)
---
[Grup input](/experimental/fluidui/reference/components/input-group/)
![Satu kontrol terpadu dengan teks https:// di sebelah kiri, input dengan placeholder example.com, dan tombol Buka di sebelah kanan, di atas baris Ketik alamat](/assets/fluidui/reference/input-group-dark.webp?theme=dark)
![Satu kontrol terpadu dengan teks https:// di sebelah kiri, input dengan placeholder example.com, dan tombol Buka di sebelah kanan, di atas baris Ketik alamat](/assets/fluidui/reference/input-group-light.webp?theme=light)
---
[Input angka](/experimental/fluidui/reference/components/number-input/)
![Dua input angka, yang pertama menampilkan 240 dengan menu tarik-turun satuan px dan yang kedua menampilkan 0.3 dengan akhiran s, di atas baris Lebar: 240px](/assets/fluidui/reference/number-input-dark.webp?theme=dark)
![Dua input angka, yang pertama menampilkan 240 dengan menu tarik-turun satuan px dan yang kedua menampilkan 0.3 dengan akhiran s, di atas baris Lebar: 240px](/assets/fluidui/reference/number-input-light.webp?theme=light)
---
[Kolom pencarian](/experimental/fluidui/reference/components/search-field/)
![Kolom pencarian dengan ikon kaca pembesar, placeholder Cari file, serta chevron sebelumnya dan berikutnya di sebelah kanan, di atas baris status yang bertuliskan 5 file](/assets/fluidui/reference/search-field-dark.webp?theme=dark)
![Kolom pencarian dengan ikon kaca pembesar, placeholder Cari file, serta chevron sebelumnya dan berikutnya di sebelah kanan, di atas baris status yang bertuliskan 5 file](/assets/fluidui/reference/search-field-light.webp?theme=light)
---
[Input OTP](/experimental/fluidui/reference/components/input-otp/)
![Enam sel kode dalam dua kelompok yang masing-masing terdiri dari tiga sel; tiga sel pertama berisi 4, 2, dan 8, di atas baris Masukkan kode enam digit](/assets/fluidui/reference/input-otp-dark.webp?theme=dark)
![Enam sel kode dalam dua kelompok yang masing-masing terdiri dari tiga sel; tiga sel pertama berisi 4, 2, dan 8, di atas baris Masukkan kode enam digit](/assets/fluidui/reference/input-otp-light.webp?theme=light)
---
[Input tag](/experimental/fluidui/reference/components/tag-input/)
![Kolom Topik dengan deskripsi di bawah labelnya dan tiga tag, go, gpu, dan desktop, masing-masing dengan tombol hapus, diikuti kotak kosong untuk menambahkan tag lain](/assets/fluidui/reference/tag-input-dark.webp?theme=dark)
![Kolom Topik dengan deskripsi di bawah labelnya dan tiga tag, go, gpu, dan desktop, masing-masing dengan tombol hapus, diikuti kotak kosong untuk menambahkan tag lain](/assets/fluidui/reference/tag-input-light.webp?theme=light)
---
[Kotak centang](/experimental/fluidui/reference/components/checkbox/)
![Tiga kotak centang berlabel: Setujui syarat dan ketentuan dalam keadaan tidak dicentang, Kirimi saya berita produk dalam keadaan dicentang, dan Pilih semua dengan tanda garis yang menunjukkan keadaan tak tentu, di atas tombol Lanjutkan yang diredupkan](/assets/fluidui/reference/checkbox-dark.webp?theme=dark)
![Tiga kotak centang berlabel: Setujui syarat dan ketentuan dalam keadaan tidak dicentang, Kirimi saya berita produk dalam keadaan dicentang, dan Pilih semua dengan tanda garis yang menunjukkan keadaan tak tentu, di atas tombol Lanjutkan yang diredupkan](/assets/fluidui/reference/checkbox-light.webp?theme=light)
---
[Sakelar](/experimental/fluidui/reference/components/switch/)
![Sakelar berlabel Mode pesawat dalam keadaan nonaktif, baris Mode pesawat nonaktif, dan sakelar kedua berlabel Wi-Fi dalam keadaan aktif](/assets/fluidui/reference/switch-dark.webp?theme=dark)
![Sakelar berlabel Mode pesawat dalam keadaan nonaktif, baris Mode pesawat nonaktif, dan sakelar kedua berlabel Wi-Fi dalam keadaan aktif](/assets/fluidui/reference/switch-light.webp?theme=light)
---
[Grup tombol radio](/experimental/fluidui/reference/components/radio-group/)
![Empat opsi radio, Starter (dipilih), Pro, Team, dan Enterprise yang diredupkan, di atas baris Paket: Starter](/assets/fluidui/reference/radio-group-dark.webp?theme=dark)
![Empat opsi radio, Starter (dipilih), Pro, Team, dan Enterprise yang diredupkan, di atas baris Paket: Starter](/assets/fluidui/reference/radio-group-light.webp?theme=light)
---
[Pilihan](/experimental/fluidui/reference/components/select/)
![Kontrol pilihan yang menampilkan Pisang dengan pop-up terbuka di bawahnya, berisi Apel, Pisang (dicentang), Ceri, dan Anggur](/assets/fluidui/reference/select-dark.webp?theme=dark)
![Kontrol pilihan yang menampilkan Pisang dengan pop-up terbuka di bawahnya, berisi Apel, Pisang (dicentang), Ceri, dan Anggur](/assets/fluidui/reference/select-light.webp?theme=light)
---
[Pilihan native](/experimental/fluidui/reference/components/native-select/)
![Kotak tarik-turun dengan placeholder Pilih bahasa dan sebuah chevron, di atas baris Pilih bahasa](/assets/fluidui/reference/native-select-dark.webp?theme=dark)
![Kotak tarik-turun dengan placeholder Pilih bahasa dan sebuah chevron, di atas baris Pilih bahasa](/assets/fluidui/reference/native-select-light.webp?theme=light)
---
[Kotak kombo](/experimental/fluidui/reference/components/combobox/)
![Kotak kombo dengan placeholder Cari framework dan daftar yang terbuka di bawahnya, menampilkan Wails, Gio, Ebitengine, dan Fyne](/assets/fluidui/reference/combobox-dark.webp?theme=dark)
![Kotak kombo dengan placeholder Cari framework dan daftar yang terbuka di bawahnya, menampilkan Wails, Gio, Ebitengine, dan Fyne](/assets/fluidui/reference/combobox-light.webp?theme=light)
---
[Penggeser](/experimental/fluidui/reference/components/slider/)
![Dua penggeser horizontal, yang pertama berada pada 40 dari 100 dengan teks Volume: 40 di bawahnya, dan yang kedua sedikit di bawah sepertiga awal jalurnya](/assets/fluidui/reference/slider-dark.webp?theme=dark)
![Dua penggeser horizontal, yang pertama berada pada 40 dari 100 dengan teks Volume: 40 di bawahnya, dan yang kedua sedikit di bawah sepertiga awal jalurnya](/assets/fluidui/reference/slider-light.webp?theme=light)
---
[Kenop putar](/experimental/fluidui/reference/components/dial/)
![Kenop putar bundar yang diatur ke posisi tengah, di samping teks Ukuran kuas: 50](/assets/fluidui/reference/dial-dark.webp?theme=dark)
![Kenop putar bundar yang diatur ke posisi tengah, di samping teks Ukuran kuas: 50](/assets/fluidui/reference/dial-light.webp?theme=light)
---
[Pemilih tanggal](/experimental/fluidui/reference/components/date-picker/)
![Tombol bertuliskan Pilih tanggal jatuh tempo dengan popup kalender terbuka di bawahnya yang menampilkan Oktober 2026, di atas teks Belum ada tanggal yang dipilih](/assets/fluidui/reference/date-picker-dark.webp?theme=dark)
![Tombol bertuliskan Pilih tanggal jatuh tempo dengan popup kalender terbuka di bawahnya yang menampilkan Oktober 2026, di atas teks Belum ada tanggal yang dipilih](/assets/fluidui/reference/date-picker-light.webp?theme=light)
---
[Kalender](/experimental/fluidui/reference/components/calendar/)
![Kalender untuk Oktober 2026 dengan menu tarik-turun bulan dan tahun serta tanggal 12 hingga 16 yang disorot sebagai rentang, di atas teks Pilih rentang](/assets/fluidui/reference/calendar-dark.webp?theme=dark)
![Kalender untuk Oktober 2026 dengan menu tarik-turun bulan dan tahun serta tanggal 12 hingga 16 yang disorot sebagai rentang, di atas teks Pilih rentang](/assets/fluidui/reference/calendar-light.webp?theme=light)
---
[Pemilih waktu](/experimental/fluidui/reference/components/time-picker/)
![Kolom waktu yang menampilkan 07:30, di atas baris Alarm pada 07:30](/assets/fluidui/reference/time-picker-dark.webp?theme=dark)
![Kolom waktu yang menampilkan 07:30, di atas baris Alarm pada 07:30](/assets/fluidui/reference/time-picker-light.webp?theme=light)
---
[Pemilih warna](/experimental/fluidui/reference/components/color-picker/)
![Pemilih warna dengan kotak saturasi ungu, penggeser rona, dan kolom heksadesimal yang menampilkan 7C3AED, di atas teks Aksen #7C3AED](/assets/fluidui/reference/color-picker-dark.webp?theme=dark)
![Pemilih warna dengan kotak saturasi ungu, penggeser rona, dan kolom heksadesimal yang menampilkan 7C3AED, di atas teks Aksen #7C3AED](/assets/fluidui/reference/color-picker-light.webp?theme=light)
@end

## Tampilan

@cards{cols="3"}
[Teks](/experimental/fluidui/reference/components/text/)
![Tiga baris teks: kalimat biasa, baris tebal yang lebih besar, dan baris panjang yang dipotong dengan elipsis](/assets/fluidui/reference/text-dark.webp?theme=dark)
![Tiga baris teks: kalimat biasa, baris tebal yang lebih besar, dan baris panjang yang dipotong dengan elipsis](/assets/fluidui/reference/text-light.webp?theme=light)
---
[Tipografi](/experimental/fluidui/reference/components/typography/)
![Judul besar, judul bagian yang lebih kecil, paragraf pembuka, teks isi, kutipan menjorok, dan catatan redup, dari yang terbesar hingga terkecil](/assets/fluidui/reference/typography-dark.webp?theme=dark)
![Judul besar, judul bagian yang lebih kecil, paragraf pembuka, teks isi, kutipan menjorok, dan catatan redup, dari yang terbesar hingga terkecil](/assets/fluidui/reference/typography-light.webp?theme=light)
---
[Lencana](/experimental/fluidui/reference/components/badge/)
![Satu baris berisi empat lencana, Default, Sekunder, Kerangka, dan Destruktif, di atas satu baris berisi tiga lencana berwarna: Dikirim dalam warna hijau, Sedang ditinjau dalam warna kuning kecokelatan, dan Beta dalam warna ungu](/assets/fluidui/reference/badge-dark.webp?theme=dark)
![Satu baris berisi empat lencana, Default, Sekunder, Kerangka, dan Destruktif, di atas satu baris berisi tiga lencana berwarna: Dikirim dalam warna hijau, Sedang ditinjau dalam warna kuning kecokelatan, dan Beta dalam warna ungu](/assets/fluidui/reference/badge-light.webp?theme=light)
---
[Avatar](/experimental/fluidui/reference/components/avatar/)
![Tiga avatar bundar dengan ukuran yang semakin besar, menampilkan inisial MK, AL, dan JR](/assets/fluidui/reference/avatar-dark.webp?theme=dark)
![Tiga avatar bundar dengan ukuran yang semakin besar, menampilkan inisial MK, AL, dan JR](/assets/fluidui/reference/avatar-light.webp?theme=light)
---
[Grup avatar](/experimental/fluidui/reference/components/avatar-group/)
![Tumpukan empat lingkaran yang saling bertumpang-tindih, tiga berisi inisial dan lingkaran keempat bertuliskan +3, di atas satu baris berisi tiga avatar lebih besar yang terpisah](/assets/fluidui/reference/avatar-group-dark.webp?theme=dark)
![Tumpukan empat lingkaran yang saling bertumpang-tindih, tiga berisi inisial dan lingkaran keempat bertuliskan +3, di atas satu baris berisi tiga avatar lebih besar yang terpisah](/assets/fluidui/reference/avatar-group-light.webp?theme=light)
---
[Tombol papan ketik](/experimental/fluidui/reference/components/kbd/)
![Dua baris teks yang masing-masing diikuti tombol papan ketik: Simpan dengan Ctrl dan S, serta Palet perintah dengan tombol command, shift, dan P](/assets/fluidui/reference/kbd-dark.webp?theme=dark)
![Dua baris teks yang masing-masing diikuti tombol papan ketik: Simpan dengan Ctrl dan S, serta Palet perintah dengan tombol command, shift, dan P](/assets/fluidui/reference/kbd-light.webp?theme=light)
---
[Ikon](/experimental/fluidui/reference/components/icon/)
![Empat ikon dalam satu baris: kaca pembesar, hati merah, roda gigi dengan guratan tipis, dan bintang yang lebih besar](/assets/fluidui/reference/icon-dark.webp?theme=dark)
![Empat ikon dalam satu baris: kaca pembesar, hati merah, roda gigi dengan guratan tipis, dan bintang yang lebih besar](/assets/fluidui/reference/icon-light.webp?theme=light)
---
[Gambar](/experimental/fluidui/reference/components/image/)
![Gambar gradien biru, ungu, dan hijau kebiruan yang ditampilkan dua kali dengan sudut membulat, pertama sebagai persegi panjang lebar 16:9 dan kedua sebagai persegi; keduanya dipangkas agar memenuhi area, dengan SVG berupa lingkaran ungu berisi tanda centang putih di sampingnya](/assets/fluidui/reference/image-dark.webp?theme=dark)
![Gambar gradien biru, ungu, dan hijau kebiruan yang ditampilkan dua kali dengan sudut membulat, pertama sebagai persegi panjang lebar 16:9 dan kedua sebagai persegi; keduanya dipangkas agar memenuhi area, dengan SVG berupa lingkaran ungu berisi tanda centang putih di sampingnya](/assets/fluidui/reference/image-light.webp?theme=light)
---
[Gambar kustom](/experimental/fluidui/reference/components/custom/)
![Tiga bilah berlabel, Penyimpanan, 72% digunakan, Memori, 35% digunakan, dan Baterai, tersisa 90%, masing-masing berupa jalur abu-abu bersudut membulat yang terisi warna aksen sesuai proporsinya](/assets/fluidui/reference/custom-dark.webp?theme=dark)
![Tiga bilah berlabel, Penyimpanan, 72% digunakan, Memori, 35% digunakan, dan Baterai, tersisa 90%, masing-masing berupa jalur abu-abu bersudut membulat yang terisi warna aksen sesuai proporsinya](/assets/fluidui/reference/custom-light.webp?theme=light)
---
[Pemisah](/experimental/fluidui/reference/components/separator/)
![Judul dan slogan, sebuah garis horizontal, lalu tiga tautan di bawahnya, Dokumentasi, Sumber, dan Blog, yang dipisahkan oleh garis vertikal pendek](/assets/fluidui/reference/separator-dark.webp?theme=dark)
![Judul dan slogan, sebuah garis horizontal, lalu tiga tautan di bawahnya, Dokumentasi, Sumber, dan Blog, yang dipisahkan oleh garis vertikal pendek](/assets/fluidui/reference/separator-light.webp?theme=light)
---
[Kerangka pemuatan](/experimental/fluidui/reference/components/skeleton/)
![Lingkaran abu-abu dengan dua bilah abu-abu yang panjangnya berbeda di sampingnya, membentuk kerangka avatar dengan judul dan subjudul](/assets/fluidui/reference/skeleton-dark.webp?theme=dark)
![Lingkaran abu-abu dengan dua bilah abu-abu yang panjangnya berbeda di sampingnya, membentuk kerangka avatar dengan judul dan subjudul](/assets/fluidui/reference/skeleton-light.webp?theme=light)
---
[Indikator putar](/experimental/fluidui/reference/components/spinner/)
![Indikator putar kecil di samping teks Menyinkronkan pustaka Anda](/assets/fluidui/reference/spinner-dark.webp?theme=dark)
![Indikator putar kecil di samping teks Menyinkronkan pustaka Anda](/assets/fluidui/reference/spinner-light.webp?theme=light)
---
[Progres](/experimental/fluidui/reference/components/progress/)
![Dua bilah progres dengan keterangan: Mengunggah foto pada 60 persen, terisi sebagian, dan Pencadangan selesai, terisi hingga ujung](/assets/fluidui/reference/progress-dark.webp?theme=dark)
![Dua bilah progres dengan keterangan: Mengunggah foto pada 60 persen, terisi sebagian, dan Pencadangan selesai, terisi hingga ujung](/assets/fluidui/reference/progress-light.webp?theme=light)
---
[Titik status](/experimental/fluidui/reference/components/status-dot/)
![Empat baris yang masing-masing berisi titik berwarna dan label: titik kuning kecokelatan untuk Build sedang berjalan, hijau untuk Pengujian lulus, merah untuk Deployment gagal, dan abu-abu untuk Agen offline](/assets/fluidui/reference/status-dot-dark.webp?theme=dark)
![Empat baris yang masing-masing berisi titik berwarna dan label: titik kuning kecokelatan untuk Build sedang berjalan, hijau untuk Pengujian lulus, merah untuk Deployment gagal, dan abu-abu untuk Agen offline](/assets/fluidui/reference/status-dot-light.webp?theme=light)
---
[Peringatan](/experimental/fluidui/reference/components/alert/)
![Dua banner berbingkai: Perubahan disimpan beserta deskripsinya, dan Tidak dapat terhubung dengan gaya destruktif berwarna merah](/assets/fluidui/reference/alert-dark.webp?theme=dark)
![Dua banner berbingkai: Perubahan disimpan beserta deskripsinya, dan Tidak dapat terhubung dengan gaya destruktif berwarna merah](/assets/fluidui/reference/alert-light.webp?theme=light)
---
[Notifikasi](/experimental/fluidui/reference/components/notification/)
![Tiga kartu notifikasi bertumpuk: Pembaruan siap sebagai informasi, Pengunggahan selesai sebagai keberhasilan, dan Penyimpanan hampir penuh sebagai peringatan; masing-masing dilengkapi simbol dan tombol tutup](/assets/fluidui/reference/notification-dark.webp?theme=dark)
![Tiga kartu notifikasi bertumpuk: Pembaruan siap sebagai informasi, Pengunggahan selesai sebagai keberhasilan, dan Penyimpanan hampir penuh sebagai peringatan; masing-masing dilengkapi simbol dan tombol tutup](/assets/fluidui/reference/notification-light.webp?theme=light)
---
[Status kosong](/experimental/fluidui/reference/components/empty/)
![Ikon folder di atas judul Belum ada proyek, satu baris deskripsi, dan tombol Buat proyek, semuanya rata tengah](/assets/fluidui/reference/empty-dark.webp?theme=dark)
![Ikon folder di atas judul Belum ada proyek, satu baris deskripsi, dan tombol Buat proyek, semuanya rata tengah](/assets/fluidui/reference/empty-light.webp?theme=light)
---
[Kartu](/experimental/fluidui/reference/components/card/)
![Kartu berjudul Paket tim dengan lencana Populer di sisi kanannya, sebuah deskripsi, harga, baris tentang jumlah pengguna, dan tombol Pilih paket](/assets/fluidui/reference/card-dark.webp?theme=dark)
![Kartu berjudul Paket tim dengan lencana Populer di sisi kanannya, sebuah deskripsi, harga, baris tentang jumlah pengguna, dan tombol Pilih paket](/assets/fluidui/reference/card-light.webp?theme=light)
---
[Item](/experimental/fluidui/reference/components/item/)
![Dua baris daftar: Dokumentasi dengan ikon dan garis tepi, serta Catatan rilis tanpa ikon dan tanpa garis tepi](/assets/fluidui/reference/item-dark.webp?theme=dark)
![Dua baris daftar: Dokumentasi dengan ikon dan garis tepi, serta Catatan rilis tanpa ikon dan tanpa garis tepi](/assets/fluidui/reference/item-light.webp?theme=light)
---
[Rasio aspek](/experimental/fluidui/reference/components/aspect-ratio/)
![Kartu dengan teks 16 : 9, lebih lebar daripada tingginya, dengan perbandingan 16 terhadap 9](/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark)
![Kartu dengan teks 16 : 9, lebih lebar daripada tingginya, dengan perbandingan 16 terhadap 9](/assets/fluidui/reference/aspect-ratio-light.webp?theme=light)
@end

## Overlay dan menu

@cards{cols="3"}
[Dialog](/experimental/fluidui/reference/components/dialog/)
![Dialog terbuka berjudul Edit profil, dengan deskripsi, input teks, dan tombol Selesai, di atas jendela yang diredupkan dengan tombol Buka dialog yang membukanya](/assets/fluidui/reference/dialog-dark.webp?theme=dark)
![Dialog terbuka berjudul Edit profil, dengan deskripsi, input teks, dan tombol Selesai, di atas jendela yang diredupkan dengan tombol Buka dialog yang membukanya](/assets/fluidui/reference/dialog-light.webp?theme=light)
---
[Dialog peringatan](/experimental/fluidui/reference/components/alert-dialog/)
![Dialog peringatan terbuka yang menanyakan Hapus proyek ini?, dengan peringatan bahwa tindakan tersebut tidak dapat dibatalkan serta tombol Batal dan Hapus, di atas jendela yang diredupkan dengan tombol Hapus proyek](/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark)
![Dialog peringatan terbuka yang menanyakan Hapus proyek ini?, dengan peringatan bahwa tindakan tersebut tidak dapat dibatalkan serta tombol Batal dan Hapus, di atas jendela yang diredupkan dengan tombol Hapus proyek](/assets/fluidui/reference/alert-dialog-light.webp?theme=light)
---
[Panel lembar](/experimental/fluidui/reference/components/sheet/)
![Panel lembar terbuka di tepi kanan berjudul Pengaturan, dengan deskripsi, input nama tampilan, sakelar Notifikasi email yang aktif, dan tombol Simpan perubahan, di atas jendela yang diredupkan](/assets/fluidui/reference/sheet-dark.webp?theme=dark)
![Panel lembar terbuka di tepi kanan berjudul Pengaturan, dengan deskripsi, input nama tampilan, sakelar Notifikasi email yang aktif, dan tombol Simpan perubahan, di atas jendela yang diredupkan](/assets/fluidui/reference/sheet-light.webp?theme=light)
---
[Laci](/experimental/fluidui/reference/components/drawer/)
![Drawer terbuka di bagian bawah jendela dengan gagang seret, judul Target gerak harian, deskripsi, penggeser, dan tombol Selesai, di atas jendela yang diredupkan](/assets/fluidui/reference/drawer-dark.webp?theme=dark)
![Drawer terbuka di bagian bawah jendela dengan gagang seret, judul Target gerak harian, deskripsi, penggeser, dan tombol Selesai, di atas jendela yang diredupkan](/assets/fluidui/reference/drawer-light.webp?theme=light)
---
[Popover](/experimental/fluidui/reference/components/popover/)
![Popover terbuka di bawah tombol Dimensi, dengan judul Dimensi, petunjuk yang diredupkan, serta dua input untuk lebar dan tinggi](/assets/fluidui/reference/popover-dark.webp?theme=dark)
![Popover terbuka di bawah tombol Dimensi, dengan judul Dimensi, petunjuk yang diredupkan, serta dua input untuk lebar dan tinggi](/assets/fluidui/reference/popover-light.webp?theme=light)
---
[Tooltip](/experimental/fluidui/reference/components/tooltip/)
![Tombol Simpan dengan petunjuk kecil di bawahnya yang sejajar dengan tepi kirinya dan bertuliskan Simpan dokumen (Ctrl+S), di sebelah tombol Bagikan](/assets/fluidui/reference/tooltip-dark.webp?theme=dark)
![Tombol Simpan dengan petunjuk kecil di bawahnya yang sejajar dengan tepi kirinya dan bertuliskan Simpan dokumen (Ctrl+S), di sebelah tombol Bagikan](/assets/fluidui/reference/tooltip-light.webp?theme=light)
---
[Kartu saat disorot](/experimental/fluidui/reference/components/hover-card/)
![Baris bertuliskan Dirilis oleh dan tautan @wails, dengan kartu terbuka di bawah tautan yang berjudul Tim Wails dan berisi deskripsi singkat](/assets/fluidui/reference/hover-card-dark.webp?theme=dark)
![Baris bertuliskan Dirilis oleh dan tautan @wails, dengan kartu terbuka di bawah tautan yang berjudul Tim Wails dan berisi deskripsi singkat](/assets/fluidui/reference/hover-card-light.webp?theme=light)
---
[Notifikasi toast](/experimental/fluidui/reference/components/toast/)
![Jendela dengan tombol Simpan dan Gagalkan serta, di sudut kanan bawahnya, dua kartu toast: Perubahan disimpan dengan tombol Urungkan dan Tutup, serta Tidak dapat menyimpan berwarna merah](/assets/fluidui/reference/toast-dark.webp?theme=dark)
![Jendela dengan tombol Simpan dan Gagalkan serta, di sudut kanan bawahnya, dua kartu toast: Perubahan disimpan dengan tombol Urungkan dan Tutup, serta Tidak dapat menyimpan berwarna merah](/assets/fluidui/reference/toast-light.webp?theme=light)
---
[Menu tarik-turun](/experimental/fluidui/reference/components/dropdown-menu/)
![Menu terbuka di bawah tombol Akun saya yang mencantumkan Profil dengan pintasan, Penagihan, pemisah, Tampilan ringkas yang dicentang, dan Bantuan dengan panah submenu](/assets/fluidui/reference/dropdown-menu-dark.webp?theme=dark)
![Menu terbuka di bawah tombol Akun saya yang mencantumkan Profil dengan pintasan, Penagihan, pemisah, Tampilan ringkas yang dicentang, dan Bantuan dengan panah submenu](/assets/fluidui/reference/dropdown-menu-light.webp?theme=light)
---
[Menu konteks](/experimental/fluidui/reference/components/context-menu/)
![Baris file bernama Quarterly report.pdf dengan menu terbuka di sebelahnya yang mencantumkan Buka, Ganti nama, pemisah, dan Pindahkan ke sampah berwarna merah](/assets/fluidui/reference/context-menu-dark.webp?theme=dark)
![Baris file bernama Quarterly report.pdf dengan menu terbuka di sebelahnya yang mencantumkan Buka, Ganti nama, pemisah, dan Pindahkan ke sampah berwarna merah](/assets/fluidui/reference/context-menu-light.webp?theme=light)
---
[Perintah](/experimental/fluidui/reference/components/command/)
![Palet perintah dengan kotak pencarian bertuliskan Ketik perintah atau cari, serta dua kelompok tindakan, File dan Tampilan, yang masing-masing tindakannya memiliki pintasan papan ketik](/assets/fluidui/reference/command-dark.webp?theme=dark)
![Palet perintah dengan kotak pencarian bertuliskan Ketik perintah atau cari, serta dua kelompok tindakan, File dan Tampilan, yang masing-masing tindakannya memiliki pintasan papan ketik](/assets/fluidui/reference/command-light.webp?theme=light)
---
[Bilah menu](/experimental/fluidui/reference/components/menubar/)
![Baris bertuliskan Tindakan terakhir: tidak ada di atas bilah menu dengan File, Edit, dan Tampilan, serta menu File yang terbuka di bawahnya dan mencantumkan Jendela baru, Buka, pemisah, dan Keluar, masing-masing dengan pintasan](/assets/fluidui/reference/menubar-dark.webp?theme=dark)
![Baris bertuliskan Tindakan terakhir: tidak ada di atas bilah menu dengan File, Edit, dan Tampilan, serta menu File yang terbuka di bawahnya dan mencantumkan Jendela baru, Buka, pemisah, dan Keluar, masing-masing dengan pintasan](/assets/fluidui/reference/menubar-light.webp?theme=light)
@end

## Navigasi

@cards{cols="3"}
[Tab](/experimental/fluidui/reference/components/tabs/)
![Baris berisi tiga tab, Akun, Kata sandi, dan Penagihan yang diredupkan, dengan tab Akun dipilih dan kartunya yang memuat bidang nama tampilan berada di bawahnya](/assets/fluidui/reference/tabs-dark.webp?theme=dark)
![Baris berisi tiga tab, Akun, Kata sandi, dan Penagihan yang diredupkan, dengan tab Akun dipilih dan kartunya yang memuat bidang nama tampilan berada di bawahnya](/assets/fluidui/reference/tabs-light.webp?theme=light)
---
[Akordeon](/experimental/fluidui/reference/components/accordion/)
![Daftar tiga pertanyaan dengan ikon chevron untuk membuka detail; pertanyaan pertama, tentang pengiriman, terbuka dan menampilkan jawabannya, sedangkan dua lainnya tertutup](/assets/fluidui/reference/accordion-dark.webp?theme=dark)
![Daftar tiga pertanyaan dengan ikon chevron untuk membuka detail; pertanyaan pertama, tentang pengiriman, terbuka dan menampilkan jawabannya, sedangkan dua lainnya tertutup](/assets/fluidui/reference/accordion-light.webp?theme=light)
---
[Dapat diciutkan](/experimental/fluidui/reference/components/collapsible/)
![Tombol bergaris tepi berlabel Tampilkan file yang diubah dengan ikon perluas, dan di bawahnya terdapat daftar terbuka berisi tiga nama file](/assets/fluidui/reference/collapsible-dark.webp?theme=dark)
![Tombol bergaris tepi berlabel Tampilkan file yang diubah dengan ikon perluas, dan di bawahnya terdapat daftar terbuka berisi tiga nama file](/assets/fluidui/reference/collapsible-light.webp?theme=light)
---
[Breadcrumb](/experimental/fluidui/reference/components/breadcrumb/)
![Jejak bertuliskan Beranda, Komponen, dan Breadcrumb yang dipisahkan oleh chevron, dengan item terakhir menggunakan teks tebal, di atas baris yang meminta pengguna mengeklik salah satu item jejak](/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark)
![Jejak bertuliskan Beranda, Komponen, dan Breadcrumb yang dipisahkan oleh chevron, dengan item terakhir menggunakan teks tebal, di atas baris yang meminta pengguna mengeklik salah satu item jejak](/assets/fluidui/reference/breadcrumb-light.webp?theme=light)
---
[Bilah jalur](/experimental/fluidui/reference/components/path-bar/)
![Jejak lima langkah, Beranda, Proyek, website, assets, dan images, yang dipisahkan oleh chevron dengan langkah terakhir disorot, di atas baris yang meminta pengguna mengeklik folder](/assets/fluidui/reference/path-bar-dark.webp?theme=dark)
![Jejak lima langkah, Beranda, Proyek, website, assets, dan images, yang dipisahkan oleh chevron dengan langkah terakhir disorot, di atas baris yang meminta pengguna mengeklik folder](/assets/fluidui/reference/path-bar-light.webp?theme=light)
---
[Paginasi](/experimental/fluidui/reference/components/pagination/)
![Baris nomor halaman 1 hingga 12, dengan halaman 4 diberi garis tepi sebagai halaman saat ini, di atas baris bertuliskan Halaman 4 dari 12](/assets/fluidui/reference/pagination-dark.webp?theme=dark)
![Baris nomor halaman 1 hingga 12, dengan halaman 4 diberi garis tepi sebagai halaman saat ini, di atas baris bertuliskan Halaman 4 dari 12](/assets/fluidui/reference/pagination-light.webp?theme=light)
---
[Menu navigasi](/experimental/fluidui/reference/components/navigation-menu/)
![Bilah menu dengan Panduan, Komponen, dan Catatan perubahan; popup Panduan terbuka di bawahnya dengan judul Pelajari toolkit serta dua tombol transparan, Instalasi dan Aplikasi pertama](/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark)
![Bilah menu dengan Panduan, Komponen, dan Catatan perubahan; popup Panduan terbuka di bawahnya dengan judul Pelajari toolkit serta dua tombol transparan, Instalasi dan Aplikasi pertama](/assets/fluidui/reference/navigation-menu-light.webp?theme=light)
---
[Bilah samping](/experimental/fluidui/reference/components/sidebar/)
![Bilah sisi tinggi berjudul Acme yang mencantumkan Kotak Masuk, Proyek, Kalender, dan Pengaturan, dengan Kotak Masuk aktif serta footer bertuliskan Masuk sebagai Alex, di samping sebaris teks yang meminta pengguna memilih tujuan](/assets/fluidui/reference/sidebar-dark.webp?theme=dark)
![Bilah sisi tinggi berjudul Acme yang mencantumkan Kotak Masuk, Proyek, Kalender, dan Pengaturan, dengan Kotak Masuk aktif serta footer bertuliskan Masuk sebagai Alex, di samping sebaris teks yang meminta pengguna memilih tujuan](/assets/fluidui/reference/sidebar-light.webp?theme=light)
---
[Daftar sumber](/experimental/fluidui/reference/components/source-list/)
![Bilah sisi berwarna dengan bagian Favorit yang memuat Terbaru, Dokumen, dan Unduhan serta bagian Lokasi yang memuat Macintosh HD dan Cloud, dengan Terbaru dipilih, di samping nama pilihan tersebut](/assets/fluidui/reference/source-list-dark.webp?theme=dark)
![Bilah sisi berwarna dengan bagian Favorit yang memuat Terbaru, Dokumen, dan Unduhan serta bagian Lokasi yang memuat Macintosh HD dan Cloud, dengan Terbaru dipilih, di samping nama pilihan tersebut](/assets/fluidui/reference/source-list-light.webp?theme=light)
---
[Karusel](/experimental/fluidui/reference/components/carousel/)
![Kartu berjudul Pegunungan, Foto 1 dari 4, dalam karusel, dengan tombol panah bulat sebelumnya dan berikutnya di kedua sisinya](/assets/fluidui/reference/carousel-dark.webp?theme=dark)
![Kartu berjudul Pegunungan, Foto 1 dari 4, dalam karusel, dengan tombol panah bulat sebelumnya dan berikutnya di kedua sisinya](/assets/fluidui/reference/carousel-light.webp?theme=light)
---
[Tumpukan kartu](/experimental/fluidui/reference/components/card-stack/)
![Kartu berjudul Buat akun, Langkah 1 dari 3, dengan tepi dua kartu lain terlihat di belakangnya, serta penghitung 1 / 3 dengan panah sebelumnya dan berikutnya di kanan bawah](/assets/fluidui/reference/card-stack-dark.webp?theme=dark)
![Kartu berjudul Buat akun, Langkah 1 dari 3, dengan tepi dua kartu lain terlihat di belakangnya, serta penghitung 1 / 3 dengan panah sebelumnya dan berikutnya di kanan bawah](/assets/fluidui/reference/card-stack-light.webp?theme=light)
@end

## Tata letak

@cards{cols="3"}
[Flex](/experimental/fluidui/reference/components/flex/)
![Kartu rilis: satu baris dengan judul Rilis 2.4 serta tombol Bagikan dan Publikasikan di sebelah kanan, satu baris tag yang membungkus, garis pemisah, dan footer dengan tanggal di sebelah kiri serta ukuran di sebelah kanan](/assets/fluidui/reference/flex-dark.webp?theme=dark)
![Kartu rilis: satu baris dengan judul Rilis 2.4 serta tombol Bagikan dan Publikasikan di sebelah kanan, satu baris tag yang membungkus, garis pemisah, dan footer dengan tanggal di sebelah kiri serta ukuran di sebelah kanan](/assets/fluidui/reference/flex-light.webp?theme=light)
---
[Grid](/experimental/fluidui/reference/components/grid/)
![Tiga kartu berukuran sama dalam satu baris, Pengunjung, Pesanan, dan Pendapatan, masing-masing dengan angka besar, serta kartu keempat, Ringkasan, dengan sebaris teks yang membentang selebar penuh di bawah ketiganya](/assets/fluidui/reference/grid-dark.webp?theme=dark)
![Tiga kartu berukuran sama dalam satu baris, Pengunjung, Pesanan, dan Pendapatan, masing-masing dengan angka besar, serta kartu keempat, Ringkasan, dengan sebaris teks yang membentang selebar penuh di bawah ketiganya](/assets/fluidui/reference/grid-light.webp?theme=light)
---
[Area gulir](/experimental/fluidui/reference/components/scroll-area/)
![Kotak berbingkai yang menampilkan daftar versi mulai dari 2.30.0 ke bawah, terpotong di bagian bawah kotak dengan bilah gulir, di atas baris yang meminta pengguna menggulir daftar](/assets/fluidui/reference/scroll-area-dark.webp?theme=dark)
![Kotak berbingkai yang menampilkan daftar versi mulai dari 2.30.0 ke bawah, terpotong di bagian bawah kotak dengan bilah gulir, di atas baris yang meminta pengguna menggulir daftar](/assets/fluidui/reference/scroll-area-light.webp?theme=light)
---
[Dapat diubah ukurannya](/experimental/fluidui/reference/components/resizable/)
![Dua kartu berdampingan, Folder di sebelah kiri dan Pesan di sebelah kanan, dengan pemisah yang memiliki gagang di antaranya](/assets/fluidui/reference/resizable-dark.webp?theme=dark)
![Dua kartu berdampingan, Folder di sebelah kiri dan Pesan di sebelah kanan, dengan pemisah yang memiliki gagang di antaranya](/assets/fluidui/reference/resizable-light.webp?theme=light)
---
[Ruang kerja dok](/experimental/fluidui/reference/components/dock-workspace/)
![Ruang kerja dengan grup tab File di sebelah kiri, grup editor main.go dan notes.md di kanan atas, serta grup Konsol di bawahnya, masing-masing dengan bilah tab](/assets/fluidui/reference/dock-workspace-dark.webp?theme=dark)
![Ruang kerja dengan grup tab File di sebelah kiri, grup editor main.go dan notes.md di kanan atas, serta grup Konsol di bawahnya, masing-masing dengan bilah tab](/assets/fluidui/reference/dock-workspace-light.webp?theme=light)
---
[Arah](/experimental/fluidui/reference/components/direction/)
![Formulir kanan-ke-kiri: label nama pengguna dalam bahasa Arab di sebelah kanan, bidang teks dengan teks placeholder berbahasa Arab, serta dua tombol, Simpan dan Batal dalam bahasa Arab, yang dimulai dari tepi kanan](/assets/fluidui/reference/direction-dark.webp?theme=dark)
![Formulir kanan-ke-kiri: label nama pengguna dalam bahasa Arab di sebelah kanan, bidang teks dengan teks placeholder berbahasa Arab, serta dua tombol, Simpan dan Batal dalam bahasa Arab, yang dimulai dari tepi kanan](/assets/fluidui/reference/direction-light.webp?theme=light)
---
[Geser dan zum](/experimental/fluidui/reference/components/pan-zoom/)
![Kanvas bertitik yang memuat kartu berjudul Poster peluncuran, dengan sebaris teks yang meminta pembaca menggulir untuk melakukan zum dan menyeret latar belakang untuk menggeser tampilan](/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark)
![Kanvas bertitik yang memuat kartu berjudul Poster peluncuran, dengan sebaris teks yang meminta pembaca menggulir untuk melakukan zum dan menyeret latar belakang untuk menggeser tampilan](/assets/fluidui/reference/pan-zoom-light.webp?theme=light)
@end

## Data

@cards{cols="3"}
[Grid data](/experimental/fluidui/reference/components/data-grid/)
![Grid data file dengan kolom Nama, Jenis, Ukuran, dan Diubah, header dengan kontrol pengurutan dan pengubahan ukuran, serta footer dengan jumlah baris, ukuran halaman, dan kontrol halaman](/assets/fluidui/reference/data-grid-dark.webp?theme=dark)
![Grid data file dengan kolom Nama, Jenis, Ukuran, dan Diubah, header dengan kontrol pengurutan dan pengubahan ukuran, serta footer dengan jumlah baris, ukuran halaman, dan kontrol halaman](/assets/fluidui/reference/data-grid-light.webp?theme=light)
---
[Tabel](/experimental/fluidui/reference/components/table/)
![Tabel berisi empat faktur dengan kolom Faktur, Pelanggan, Status, dan Jumlah, dengan jumlah diratakan ke kanan](/assets/fluidui/reference/table-dark.webp?theme=dark)
![Tabel berisi empat faktur dengan kolom Faktur, Pelanggan, Status, dan Jumlah, dengan jumlah diratakan ke kanan](/assets/fluidui/reference/table-light.webp?theme=light)
---
[Tabel data](/experimental/fluidui/reference/components/data-table/)
![Tabel data faktur dengan kotak pencarian, tombol Kolom, header kolom yang dapat diurutkan, kotak centang pada setiap baris, serta footer dengan kontrol halaman dan jumlah pilihan](/assets/fluidui/reference/data-table-dark.webp?theme=dark)
![Tabel data faktur dengan kotak pencarian, tombol Kolom, header kolom yang dapat diurutkan, kotak centang pada setiap baris, serta footer dengan kontrol halaman dan jumlah pilihan](/assets/fluidui/reference/data-table-light.webp?theme=light)
---
[Tampilan pohon](/experimental/fluidui/reference/components/tree-view/)
![Pohon proyek Go dengan folder cmd dan internal terbuka, ikon file, ukuran file setelah setiap nama, serta file server dipilih](/assets/fluidui/reference/tree-view-dark.webp?theme=dark)
![Pohon proyek Go dengan folder cmd dan internal terbuka, ikon file, ukuran file setelah setiap nama, serta file server dipilih](/assets/fluidui/reference/tree-view-light.webp?theme=light)
---
[Daftar virtual](/experimental/fluidui/reference/components/virtual-list/)
![Daftar baris log bernomor yang dapat digulir dalam rupa huruf monospace, dengan baris di bawahnya yang menyatakan baris mana yang dipilih](/assets/fluidui/reference/virtual-list-dark.webp?theme=dark)
![Daftar baris log bernomor yang dapat digulir dalam rupa huruf monospace, dengan baris di bawahnya yang menyatakan baris mana yang dipilih](/assets/fluidui/reference/virtual-list-light.webp?theme=light)
---
[Grid virtual](/experimental/fluidui/reference/components/virtual-grid/)
![Grid kartu foto, masing-masing dengan pratinjau berwarna dan nama file, dengan satu kartu dipilih serta baris di bawahnya yang menyatakan kartu mana yang dipilih](/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark)
![Grid kartu foto, masing-masing dengan pratinjau berwarna dan nama file, dengan satu kartu dipilih serta baris di bawahnya yang menyatakan kartu mana yang dipilih](/assets/fluidui/reference/virtual-grid-light.webp?theme=light)
---
[Bagan](/experimental/fluidui/reference/components/chart/)
![Bagan batang kunjungan bulanan selama enam bulan, dengan batang Web berwarna biru dan batang Mobile kedua untuk setiap bulan, sebuah legenda, serta satu baris di bawahnya](/assets/fluidui/reference/chart-dark.webp?theme=dark)
![Bagan batang kunjungan bulanan selama enam bulan, dengan batang Web berwarna biru dan batang Mobile kedua untuk setiap bulan, sebuah legenda, serta satu baris di bawahnya](/assets/fluidui/reference/chart-light.webp?theme=light)
---
[Sarang lebah](/experimental/fluidui/reference/components/honeycomb/)
![Kisi berjudul yang berisi ubin heksagonal, satu untuk setiap kota, masing-masing menampilkan jumlah pesanannya dan diberi gradasi warna dari ungu muda hingga ungu tua berdasarkan jumlah tersebut, dengan legenda dari 18 hingga 95 di bawahnya](/assets/fluidui/reference/honeycomb-dark.webp?theme=dark)
![Kisi berjudul yang berisi ubin heksagonal, satu untuk setiap kota, masing-masing menampilkan jumlah pesanannya dan diberi gradasi warna dari ungu muda hingga ungu tua berdasarkan jumlah tersebut, dengan legenda dari 18 hingga 95 di bawahnya](/assets/fluidui/reference/honeycomb-light.webp?theme=light)
---
[Daftar pemeriksa](/experimental/fluidui/reference/components/inspector-list/)
![Daftar deklarasi CSS untuk button.primary, masing-masing dengan kotak centang, nama, nilai, dan baris sumber, dengan satu warna memiliki swatch biru dan satu deklarasi dicoret](/assets/fluidui/reference/inspector-list-dark.webp?theme=dark)
![Daftar deklarasi CSS untuk button.primary, masing-masing dengan kotak centang, nama, nilai, dan baris sumber, dengan satu warna memiliki swatch biru dan satu deklarasi dicoret](/assets/fluidui/reference/inspector-list-light.webp?theme=light)
---
[Tampilan kerangka](/experimental/fluidui/reference/components/outline-view/)
![Kerangka dokumen HTML dengan html, body, dan main terbuka, setiap elemen digambar sebagai tag, serta baris di bawahnya yang menyatakan elemen mana yang dipilih](/assets/fluidui/reference/outline-view-dark.webp?theme=dark)
![Kerangka dokumen HTML dengan html, body, dan main terbuka, setiap elemen digambar sebagai tag, serta baris di bawahnya yang menyatakan elemen mana yang dipilih](/assets/fluidui/reference/outline-view-light.webp?theme=light)
---
[Model kotak](/experimental/fluidui/reference/components/box-model/)
![Kotak bersarang berlabel margin, border, dan padding di sekeliling kotak konten berukuran 320 kali 96](/assets/fluidui/reference/box-model-dark.webp?theme=dark)
![Kotak bersarang berlabel margin, border, dan padding di sekeliling kotak konten berukuran 320 kali 96](/assets/fluidui/reference/box-model-light.webp?theme=light)
---
[Kisi piksel](/experimental/fluidui/reference/components/pixel-grid/)
![Kisi sel dengan sel merah membentuk hati, serta baris di bawahnya yang menunjukkan baris dan kolom yang sedang ditunjuk penunjuk](/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark)
![Kisi sel dengan sel merah membentuk hati, serta baris di bawahnya yang menunjukkan baris dan kolom yang sedang ditunjuk penunjuk](/assets/fluidui/reference/pixel-grid-light.webp?theme=light)
---
[Graf gaya](/experimental/fluidui/reference/components/force-graph/)
![Graf tujuh paket Go berupa lingkaran berwarna yang dihubungkan oleh garis, dengan paket server dipilih dan baris di bawahnya menampilkan namanya](/assets/fluidui/reference/force-graph-dark.webp?theme=dark)
![Graf tujuh paket Go berupa lingkaran berwarna yang dihubungkan oleh garis, dengan paket server dipilih dan baris di bawahnya menampilkan namanya](/assets/fluidui/reference/force-graph-light.webp?theme=light)
---
[Alur](/experimental/fluidui/reference/components/flow/)
![Kanvas alur kerja berlatar titik-titik dengan simpul Webhook yang terhubung ke simpul Validate dan Save, yang keduanya terhubung ke simpul Notify, disertai panah dan label pada satu baris](/assets/fluidui/reference/flow-dark.webp?theme=dark)
![Kanvas alur kerja berlatar titik-titik dengan simpul Webhook yang terhubung ke simpul Validate dan Save, yang keduanya terhubung ke simpul Notify, disertai panah dan label pada satu baris](/assets/fluidui/reference/flow-light.webp?theme=light)
@end

## Dokumen

@cards{cols="3"}
[Tampilan Markdown](/experimental/fluidui/reference/components/markdown-view/)
![Dokumen Markdown dengan judul Memulai, sebuah tautan, tabel perintah dua kolom, blok kode Go, dan baris di bawahnya untuk tautan terakhir](/assets/fluidui/reference/markdown-view-dark.webp?theme=dark)
![Dokumen Markdown dengan judul Memulai, sebuah tautan, tabel perintah dua kolom, blok kode Go, dan baris di bawahnya untuk tautan terakhir](/assets/fluidui/reference/markdown-view-light.webp?theme=light)
---
[Tampilan teks](/experimental/fluidui/reference/components/text-view/)
![Berkas sumber Go dengan nomor baris serta kata kunci, string, dan pemanggilan fungsi yang diwarnai sesuai sintaks](/assets/fluidui/reference/text-view-dark.webp?theme=dark)
![Berkas sumber Go dengan nomor baris serta kata kunci, string, dan pemanggilan fungsi yang diwarnai sesuai sintaks](/assets/fluidui/reference/text-view-light.webp?theme=light)
---
[Editor teks kaya](/experimental/fluidui/reference/components/rich-text-editor/)
![Editor berisi catatan rilis dengan judul, paragraf yang memuat kata bercetak tebal dan miring, serta daftar berpoin, dengan jumlah karakter di bawahnya](/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark)
![Editor berisi catatan rilis dengan judul, paragraf yang memuat kata bercetak tebal dan miring, serta daftar berpoin, dengan jumlah karakter di bawahnya](/assets/fluidui/reference/rich-text-editor-light.webp?theme=light)
---
[Tampilan diff](/experimental/fluidui/reference/components/diff-view/)
![Diff terpadu dari fungsi Go, dengan satu baris yang dihapus berwarna merah dan dua baris yang ditambahkan berwarna hijau, serta nomor baris di sebelah kiri](/assets/fluidui/reference/diff-view-dark.webp?theme=dark)
![Diff terpadu dari fungsi Go, dengan satu baris yang dihapus berwarna merah dan dua baris yang ditambahkan berwarna hijau, serta nomor baris di sebelah kiri](/assets/fluidui/reference/diff-view-light.webp?theme=light)
---
[Terminal](/experimental/fluidui/reference/components/terminal/)
![Tombol Jalankan pengujian di atas terminal yang menampilkan prompt hijau, perintah go test, satu baris paket yang lulus, satu baris dengan FAIL berwarna merah, dan prompt baru](/assets/fluidui/reference/terminal-dark.webp?theme=dark)
![Tombol Jalankan pengujian di atas terminal yang menampilkan prompt hijau, perintah go test, satu baris paket yang lulus, satu baris dengan FAIL berwarna merah, dan prompt baru](/assets/fluidui/reference/terminal-light.webp?theme=light)
@end

## Media

@cards{cols="3"}
[Peta](/experimental/fluidui/reference/components/map/)
![Peta Eropa Barat dengan tiga penanda untuk London, Paris, dan Berlin, tombol zoom di salah satu sudut, serta baris atribusi di bagian bawah, di atas baris yang meminta pembaca untuk menyeret, menggulir, dan mengeklik penanda](/assets/fluidui/reference/map-dark.webp?theme=dark)
![Peta Eropa Barat dengan tiga penanda untuk London, Paris, dan Berlin, tombol zoom di salah satu sudut, serta baris atribusi di bagian bawah, di atas baris yang meminta pembaca untuk menyeret, menggulir, dan mengeklik penanda](/assets/fluidui/reference/map-light.webp?theme=light)
---
[Penampil PDF](/experimental/fluidui/reference/components/pdf-viewer/)
![Penampil PDF dengan bilah alat berisi panah halaman, kotak halaman, dan tombol zoom, kolom gambar mini halaman di sebelah kiri, serta sampul brosur This is Wales di sampingnya yang menampilkan kota pelabuhan dengan rumah-rumah berwarna di bawah puncak menara gereja](/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark)
![Penampil PDF dengan bilah alat berisi panah halaman, kotak halaman, dan tombol zoom, kolom gambar mini halaman di sebelah kiri, serta sampul brosur This is Wales di sampingnya yang menampilkan kota pelabuhan dengan rumah-rumah berwarna di bawah puncak menara gereja](/assets/fluidui/reference/pdf-viewer-light.webp?theme=light)
---
[Perbandingan gambar](/experimental/fluidui/reference/components/image-comparison/)
![Pemandangan yang digambar dua kali, dengan warna sejuk di sebelah kiri pembatas vertikal dan warna hangat di sebelah kanan, label Asli dan Bergradasi di sudut-sudutnya, serta gagang bundar pada pembatas](/assets/fluidui/reference/image-comparison-dark.webp?theme=dark)
![Pemandangan yang digambar dua kali, dengan warna sejuk di sebelah kiri pembatas vertikal dan warna hangat di sebelah kanan, label Asli dan Bergradasi di sudut-sudutnya, serta gagang bundar pada pembatas](/assets/fluidui/reference/image-comparison-light.webp?theme=light)
---
[Video](/experimental/fluidui/reference/components/video/)
![Video musik Lion karya Casi sedang diputar, dengan sederet kontrol di bawahnya: jeda, linimasa, waktu, bisukan, volume, dan layar penuh](/assets/fluidui/reference/video-dark.webp?theme=dark)
![Video musik Lion karya Casi sedang diputar, dengan sederet kontrol di bawahnya: jeda, linimasa, waktu, bisukan, volume, dan layar penuh](/assets/fluidui/reference/video-light.webp?theme=light)
@end

## Percakapan

@cards{cols="3"}
[Percakapan](/experimental/fluidui/reference/components/conversation/)
![Percakapan antara pengguna dan asisten: dua pesan pengguna dan balasan asisten dengan baris Baca config.go yang ditandai selesai serta baris Jalankan go test yang ditandai sedang berjalan](/assets/fluidui/reference/conversation-dark.webp?theme=dark)
![Percakapan antara pengguna dan asisten: dua pesan pengguna dan balasan asisten dengan baris Baca config.go yang ditandai selesai serta baris Jalankan go test yang ditandai sedang berjalan](/assets/fluidui/reference/conversation-light.webp?theme=light)
---
[Penggulir pesan](/experimental/fluidui/reference/components/message-scroller/)
![Riwayat yang dapat digulir dengan penanda Hari ini, diikuti pesan bergantian dari pengguna dan CI, serta bilah gulir di sebelah kanan](/assets/fluidui/reference/message-scroller-dark.webp?theme=dark)
![Riwayat yang dapat digulir dengan penanda Hari ini, diikuti pesan bergantian dari pengguna dan CI, serta bilah gulir di sebelah kanan](/assets/fluidui/reference/message-scroller-light.webp?theme=light)
---
[Pesan](/experimental/fluidui/reference/components/message/)
![Tiga pesan: pesan pengguna di sebelah kanan, pesan dari Riley di sebelah kiri dengan status Dilihat serta tindakan Balas dan Salin, dan pemberitahuan sistem bahwa Riley telah bergabung](/assets/fluidui/reference/message-dark.webp?theme=dark)
![Tiga pesan: pesan pengguna di sebelah kanan, pesan dari Riley di sebelah kiri dengan status Dilihat serta tindakan Balas dan Salin, dan pemberitahuan sistem bahwa Riley telah bergabung](/assets/fluidui/reference/message-light.webp?theme=light)
---
[Gelembung](/experimental/fluidui/reference/components/bubble/)
![Gelembung pesan masuk bertuliskan Makan siang pukul dua belas, dan gelembung pesan terkirim di sebelah kanan dengan reaksi Suka yang menampilkan jumlah 2](/assets/fluidui/reference/bubble-dark.webp?theme=dark)
![Gelembung pesan masuk bertuliskan Makan siang pukul dua belas, dan gelembung pesan terkirim di sebelah kanan dengan reaksi Suka yang menampilkan jumlah 2](/assets/fluidui/reference/bubble-light.webp?theme=light)
---
[Penyusun pesan](/experimental/fluidui/reference/components/composer/)
![Kotak pesan dengan teks pengganti Tulis balasan, petunjuk tentang Enter dan Shift+Enter, serta tombol Kirim, dengan baris status di bawahnya](/assets/fluidui/reference/composer-dark.webp?theme=dark)
![Kotak pesan dengan teks pengganti Tulis balasan, petunjuk tentang Enter dan Shift+Enter, serta tombol Kirim, dengan baris status di bawahnya](/assets/fluidui/reference/composer-light.webp?theme=light)
---
[Masukan prompt](/experimental/fluidui/reference/components/prompt-input/)
![Kotak prompt multibaris dengan teks pengganti Minta asisten mengubah sesuatu, petunjuk di bagian bawah, dan tombol Kirim, dengan baris status di bawahnya](/assets/fluidui/reference/prompt-input-dark.webp?theme=dark)
![Kotak prompt multibaris dengan teks pengganti Minta asisten mengubah sesuatu, petunjuk di bagian bawah, dan tombol Kirim, dengan baris status di bawahnya](/assets/fluidui/reference/prompt-input-light.webp?theme=light)
---
[Lampiran](/experimental/fluidui/reference/components/attachment/)
![Tiga chip berkas: report.pdf selesai dengan tombol hapus, design-assets.zip sedang diunggah sebesar 60 persen, dan contract.docx dalam status kesalahan](/assets/fluidui/reference/attachment-dark.webp?theme=dark)
![Tiga chip berkas: report.pdf selesai dengan tombol hapus, design-assets.zip sedang diunggah sebesar 60 persen, dan contract.docx dalam status kesalahan](/assets/fluidui/reference/attachment-light.webp?theme=light)
---
[Penanda](/experimental/fluidui/reference/components/marker/)
![Penanda Hari ini di atas sebuah pesan, dan di bawahnya penanda Pesan belum dibaca dengan catatan bahwa aktivitas baru dimulai di sini](/assets/fluidui/reference/marker-dark.webp?theme=dark)
![Penanda Hari ini di atas sebuah pesan, dan di bawahnya penanda Pesan belum dibaca dengan catatan bahwa aktivitas baru dimulai di sini](/assets/fluidui/reference/marker-light.webp?theme=light)
---
[Penalaran](/experimental/fluidui/reference/components/reasoning/)
![Dua baris penalaran: baris Pemikiran yang terbuka dengan dua paragraf Markdown, dan baris Sedang berpikir yang masih berjalan](/assets/fluidui/reference/reasoning-dark.webp?theme=dark)
![Dua baris penalaran: baris Pemikiran yang terbuka dengan dua paragraf Markdown, dan baris Sedang berpikir yang masih berjalan](/assets/fluidui/reference/reasoning-light.webp?theme=light)
---
[Pemanggilan alat](/experimental/fluidui/reference/components/tool-call/)
![Empat baris pemanggilan alat: Read yang selesai, Edit yang terbuka dengan diff berwarna, baris Bash yang sedang berjalan, dan baris Bash yang gagal](/assets/fluidui/reference/tool-call-dark.webp?theme=dark)
![Empat baris pemanggilan alat: Read yang selesai, Edit yang terbuka dengan diff berwarna, baris Bash yang sedang berjalan, dan baris Bash yang gagal](/assets/fluidui/reference/tool-call-light.webp?theme=light)
---
[Grup kerja](/experimental/fluidui/reference/components/work-group/)
![Grup kerja terlipat yang menampilkan Telah menjalankan 2 perintah dan membaca 2 file, di atas grup berjalan yang terbuka dan menampilkan Read yang selesai serta go test yang sedang berjalan](/assets/fluidui/reference/work-group-dark.webp?theme=dark)
![Grup kerja terlipat yang menampilkan Telah menjalankan 2 perintah dan membaca 2 file, di atas grup berjalan yang terbuka dan menampilkan Read yang selesai serta go test yang sedang berjalan](/assets/fluidui/reference/work-group-light.webp?theme=light)
---
[Daftar tugas](/experimental/fluidui/reference/components/task-list/)
![Daftar empat langkah: langkah pertama dicentang, langkah kedua ditandai sedang berjalan, dan dua langkah menunggu](/assets/fluidui/reference/task-list-dark.webp?theme=dark)
![Daftar empat langkah: langkah pertama dicentang, langkah kedua ditandai sedang berjalan, dan dua langkah menunggu](/assets/fluidui/reference/task-list-light.webp?theme=light)
---
[Kartu rencana](/experimental/fluidui/reference/components/plan-card/)
![Kartu rencana dengan judul, tiga langkah bernomor, tombol menu di header, tombol Lanjutkan perencanaan dan Terapkan rencana, serta baris status di bawahnya](/assets/fluidui/reference/plan-card-dark.webp?theme=dark)
![Kartu rencana dengan judul, tiga langkah bernomor, tombol menu di header, tombol Lanjutkan perencanaan dan Terapkan rencana, serta baris status di bawahnya](/assets/fluidui/reference/plan-card-light.webp?theme=light)
---
[Permintaan persetujuan](/experimental/fluidui/reference/components/approval-request/)
![Kartu persetujuan untuk sebuah perintah, yang menampilkan perintah go test dalam font monospace, alasannya, baris Menunggu persetujuan dengan tombol Tolak dan Setujui serta menu Lainnya, dan baris status di bawahnya](/assets/fluidui/reference/approval-request-dark.webp?theme=dark)
![Kartu persetujuan untuk sebuah perintah, yang menampilkan perintah go test dalam font monospace, alasannya, baris Menunggu persetujuan dengan tombol Tolak dan Setujui serta menu Lainnya, dan baris status di bawahnya](/assets/fluidui/reference/approval-request-light.webp?theme=light)
---
[Kuesioner](/experimental/fluidui/reference/components/questionnaire/)
![Kuesioner pada pertanyaan pertamanya, Pilih ruang kerja Anda, dengan pilihan Pribadi dan Tim, bilah kemajuan, tombol Kembali dan Lanjutkan, serta baris status di bawahnya](/assets/fluidui/reference/questionnaire-dark.webp?theme=dark)
![Kuesioner pada pertanyaan pertamanya, Pilih ruang kerja Anda, dengan pilihan Pribadi dan Tim, bilah kemajuan, tombol Kembali dan Lanjutkan, serta baris status di bawahnya](/assets/fluidui/reference/questionnaire-light.webp?theme=light)
@end
