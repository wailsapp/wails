---
title: "Wails v3.2.0: FluidUI dan Constructor"
description: "FluidUI, toolkit UI yang digambar GPU untuk menulis seluruh aplikasi dalam Go, dan Constructor, editor visual yang dibuat dengannya. Ditambah dukungan ponsel dan wails3 mcp yang keluar dari status eksperimental, serta 136 perbaikan."
authors: ["leaanthony"]
tags: ["wails", "v3", "release", "fluidui", "constructor"]
date: "2026-12-23"
slug: "blog/wails-v3-2-released"
image: "/assets/blog-images/v3-2-share.jpg"
sourcePath: "blog/wails-v3-2-released.md"
---

@video{src="/assets/videos/fluidui-release-av1.mp4, /assets/videos/fluidui-release-h264.mp4" poster="/assets/videos/fluidui-release-poster.webp" title="Memperkenalkan FluidUI, eksperimen Wails" width="1280" height="720"}

Saat ini dunia aplikasi desktop sedang mengalami masa yang luar biasa. Tampaknya setiap minggu hadir framework baru, atau bahasa baru dengan framework UI. Ketika saya pertama kali memulai Wails pada 2018, trio utama HTML, JS, dan CSS merupakan pilihan terbaik yang tersedia untuk UI desktop yang kaya. Kini, berkat kemajuan AI, UI yang cepat dan indah dapat dibuat tanpa memerlukan teknologi web.

Wails selalu berkomitmen untuk menghadirkan pengalaman terbaik dalam mengembangkan aplikasi desktop, dan rilis ini melanjutkan komitmen tersebut. Hari ini kami merilis FluidUI, framework UI yang dirender GPU untuk aplikasi Wails. Framework ini dilengkapi dengan lebih dari 100 komponen, tetapi API-nya cukup fleksibel untuk mem-porting aplikasi Wails Anda yang sudah ada agar menggunakannya. Kami melakukannya pada `wails3 setup`: kami meminta Claude mem-porting-nya ke FluidUI, dan hasilnya luar biasa. Bersama FluidUI, kami juga merilis Constructor, sebuah IDE untuk membantu membuat aplikasi menggunakan FluidUI. Constructor adalah upaya ambisius untuk memperkenalkan cara yang lebih baik dalam membuat aplikasi, memberikan wawasan yang lebih mendalam tentang cara kerjanya, dan menyediakan perkakas developer yang sudah dikenal. Selama masih dalam tahap eksperimental, tentu akan ada banyak bagian yang belum sempurna, tetapi kami harap Anda menikmatinya seperti kami.

## Memperkenalkan FluidUI

FluidUI adalah toolkit untuk membuat antarmuka pengguna dalam Go. Anda mendeskripsikan jendela dengan fungsi Go, lalu FluidUI menggambarnya di GPU. Tidak ada HTML, JavaScript, ataupun web view.

FluidUI merupakan bagian dari Wails, bukan penggantinya. Jendela FluidUI adalah jendela Wails, sehingga menu, dialog, baki sistem, event, dan layanan tetap berfungsi seperti sekarang. Jika Anda sudah puas dengan frontend web Anda, tidak ada yang berubah. Jika Anda pernah ingin tetap menggunakan Go untuk seluruh aplikasi, kini Anda bisa melakukannya.

Berikut aplikasi lengkap: sebaris teks dan sebuah tombol.

```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	greeting := fluidui.NewProperty("Hello")
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello from Go")
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@columns
@column
@image{light="/assets/blog-images/v3-2-hello-light.webp" dark="/assets/blog-images/v3-2-hello-dark.webp" alt="Jendela hello saat dibuka: Hello di atas tombol Greet yang lebar" caption="Saat dibuka."}
@end
@column
@image{light="/assets/blog-images/v3-2-hello-greeted-light.webp" dark="/assets/blog-images/v3-2-hello-greeted-dark.webp" alt="Jendela hello setelah menekan Greet: Hello from Go di atas tombol Greet" caption="Setelah menekan Greet."}
@end
@end

`greeting` adalah sebuah `Property`, yaitu nilai yang diikuti oleh jendela. Tekan tombol, properti berubah, dan teks ikut berubah. Itulah keseluruhan modelnya: state Anda berada di Go, dan jendela selalu mengikutinya.

### Apa saja yang tersedia

- **Komponen.** Tombol, field, tabel, data grid, tree, bagan, dialog, panel docking, penampil PDF, video, peta, dan banyak lagi, masing-masing dengan [halaman referensi](/experimental/fluidui/reference/).
- **Dua tampilan, terang dan gelap.** Borealis dan Australis, masing-masing dengan tema terang dan gelap, atau gunakan warna Anda sendiri.
- **Gerakan.** Animasi masuk, keluar, transisi, dan morph pada elemen apa pun, serta shader Anda sendiri yang ditulis dalam Kage untuk kebutuhan lainnya.
- **State dan aksi.** Properti, binding, formulir, dan daftar, ditambah `Job` untuk pekerjaan berdurasi panjang dengan progres dan pembatalan, serta `ReportError` untuk error yang terjadi di luar thread UI.
- **Semua desktop dan ponsel.** macOS, Windows, dan Linux, dengan aplikasi yang sama berjalan di iOS dan Android.
- **Dibuat untuk agen.** `wails3 shot` menggambar jendela ke PNG tanpa layar, dan selama pengembangan, agen AI dapat melihat serta menggunakan aplikasi Anda yang sedang berjalan.

@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="Galeri komponen: sidebar berisi bagian-bagian dengan kotak pencarian di atasnya, serta dasbor yang memuat ubin statistik, bagan, kalender, dan tabel tugas" expand}

*Galeri komponen, dari `wails3 init -t fluid-components`. Setiap bagian aktif dan kode Go-nya tersedia untuk disalin.*

### Kemampuan yang dimungkinkan oleh GPU

Karena FluidUI menggambar sendiri setiap piksel, jendela tidak harus berbentuk persegi panjang yang diam di tempat. Ini adalah Forma, studio gradien kecil. Inspector-nya muncul keluar sebagai jendela tersendiri lalu berlabuh kembali, dengan transisi yang digambar oleh shader:

@video{src="/assets/videos/forma-shaders-av1.mp4, /assets/videos/forma-shaders-h264.mp4" poster="/assets/videos/forma-shaders-poster.webp" title="Forma: Inspector yang muncul keluar sebagai jendela tersendiri lalu berlabuh kembali, digambar dengan shader" width="1920" height="1202"}

Yang satu ini memang sekadar pamer kemampuan. Tekan tombol dan seluruh jendela berubah menjadi bendera yang tertiup angin. Kontrol di atasnya tetap berfungsi: ubah warnanya, dan warna kain ikut berubah.

@video{src="/assets/videos/flag-demo-av1.mp4, /assets/videos/flag-demo-h264.mp4" poster="/assets/videos/flag-demo-poster.webp" title="Jendela FluidUI berubah menjadi bendera yang berkibar dan tetap dapat diklik saat bergerak" width="1920" height="1202"}

### Dibuat dengan FluidUI

FluidUI tidak hanya untuk alat kecil. Firebird adalah alat untuk mem-porting game dari Windows atau Mac berbasis Intel ke Apple silicon, dan dibuat dengan FluidUI: library, pencarian, unduhan, serta progres konversinya seluruhnya digambar di GPU.

@video{src="/assets/videos/firebird-demo-av1.mp4, /assets/videos/firebird-demo-h264.mp4" poster="/assets/videos/firebird-demo-poster.webp" title="Firebird, yang dibuat dengan FluidUI, menemukan game, mengunduhnya, lalu mem-porting-nya ke Apple silicon" width="1920" height="1268"}

### Mulai dari tata letak

`wails3 init` menyediakan template untuk bentuk yang paling umum digunakan aplikasi desktop:

@carousel{label="Template tata letak sebagaimana dibuat oleh wails3 init"}
@image{light="/assets/blog-images/v3-2-fluid-sidebar-light.webp" dark="/assets/blog-images/v3-2-fluid-sidebar-dark.webp" alt="Proyek fluid-sidebar baru: sidebar dengan nama proyek serta Home, Projects, dan Settings, di samping halaman Home"}

**`fluid-sidebar`.** Sidebar berisi halaman-halaman di samping halaman yang Anda pilih.
---
@image{light="/assets/blog-images/v3-2-fluid-tray-light.webp" dark="/assets/blog-images/v3-2-fluid-tray-dark.webp" alt="Panel fluid-tray: nama proyek, durasi berjalannya proyek, tombol alih Running dan Notifications, serta Quit"}

**`fluid-tray`.** Panel kecil yang dibuka oleh ikon baki sistem.
---
@image{light="/assets/blog-images/v3-2-fluid-navbar-light.webp" dark="/assets/blog-images/v3-2-fluid-navbar-dark.webp" alt="Proyek fluid-navbar baru: bilah atas dengan pencarian, Help, dan avatar, di atas sidebar halaman serta Overview dengan tiga angka"}

**`fluid-navbar`.** Navbar melintang di bagian atas, di atas sidebar dan halaman.
---
@image{light="/assets/blog-images/v3-2-fluid-list-detail-light.webp" dark="/assets/blog-images/v3-2-fluid-list-detail-dark.webp" alt="Proyek fluid-list-detail baru: daftar kontak di sebelah kiri dan detail kontak yang dipilih di sebelah kanan, dengan pemisah di antaranya"}

**`fluid-list-detail`.** Daftar di samping entri yang dipilih, dengan pemisah yang dapat diseret.
---
@image{light="/assets/blog-images/v3-2-fluid-wizard-light.webp" dark="/assets/blog-images/v3-2-fluid-wizard-dark.webp" alt="Langkah pertama proyek fluid-wizard baru: Step 1 of 4 dengan bilah progres, halaman Welcome, serta tombol Back dan Next"}

**`fluid-wizard`.** Langkah-langkah dengan bilah progres, Back, dan Next.
---
@image{light="/assets/blog-images/v3-2-fluid-launcher-light.webp" dark="/assets/blog-images/v3-2-fluid-launcher-dark.webp" alt="Jendela fluid-launcher: field pencarian di atas daftar perintah, serta petunjuk bahwa Ctrl+Shift+Space akan memunculkannya kembali"}

**`fluid-launcher`.** Peluncur perintah yang dapat dimunculkan kembali dengan pintasan global.
@end

### Di ponsel Anda

Aplikasi yang sama berjalan di iPhone, iPad, dan Android. Pada layar sempit, sidebar galeri berubah menjadi pemilih, dan setiap bagian memenuhi lebar layar. Tidak ada bagian kode yang dikhususkan untuk satu platform.

@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="Galeri komponen pada dua ponsel Android: satu menampilkan dasbor berisi ubin statistik dan kartu profil, sedangkan yang lain menampilkan bagian bagan; masing-masing berada di bawah logo Wails dan pemilih bagian" expand}

## Memperkenalkan Constructor

Constructor adalah editor visual untuk FluidUI, dan dibuat dengan FluidUI. Anda menyusun layar dari library komponen, menghubungkannya ke kode Go Anda, menjalankannya, lalu mengamati apa yang terjadi di dalamnya.

Constructor mengikuti aplikasi dari awal hingga akhir:

- **Desain.** Seret komponen ke kanvas, lalu atur properti, gaya, dan gerakannya di Inspector. Layar merupakan file view JSON biasa yang berada di dalam proyek Anda, di samping kode Go.
- **Kode.** Edit kode Go di balik view, dengan pelengkapan dan laporan masalah dari gopls.
- **Uji.** Jalankan aplikasi dan telusuri sebuah klik melalui tindakan, perubahan properti, dan kontrol yang dipicunya. Tetapkan breakpoint, lalu arahkan kursor untuk melihat nilai variabel.
- **Deploy.** Build, kemas, dan tanda tangani untuk macOS, Windows, dan Linux, serta untuk iOS dan Android.

@carousel{label="Tahapan Constructor"}
@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Desain: Library komponen di sebelah kiri, kanvas di tengah yang menampilkan view dan hal-hal yang terhubung dengannya, serta Inspector di sebelah kanan"}

**Desain.** Library, kanvas, dan Inspector.
---
@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Pengujian: Timeline aplikasi yang sedang berjalan, dengan klik Save dipilih beserta tindakan, perubahan properti, dan kontrol yang dipicunya"}

**Uji.** Timeline aplikasi yang sedang berjalan.
---
@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy: identitas aplikasi dan hasil yang dibuat Package di sebelah kiri, dengan Build dan Package di bagian bawahnya, serta Pipeline di sebelah kanan, mulai dari view, melalui proses kompilasi, hingga setiap paket Linux"}

**Deploy.** Hasil yang dibuat Package dan pipeline yang membuatnya.
@end

Saat pertama kali membukanya, layar Start menyediakan enam tutorial singkat yang masing-masing berdurasi dua hingga empat menit, mulai dari membuat layar pertama hingga mengemasnya untuk orang lain. Constructor juga dapat menyerahkan sebuah komponen kepada agen AI: jelaskan apa yang Anda inginkan, lalu agen tersebut akan membuatnya di Constructor sementara Anda menyaksikannya.

```sh
wails3 constructor
```

## Cobalah

FluidUI dan Constructor masih **eksperimental**. API dan format filenya dapat berubah antar-rilis, dan masih ada bagian yang belum sempurna, yang dicantumkan secara terbuka dalam [Batasan yang diketahui](/experimental/fluidui/what-to-expect/). Justru karena itulah kami ingin Anda mencobanya sekarang.

[Instal Go dan `wails3`](/experimental/fluidui/install/), lalu:

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

Ganti `fluid-starter` dengan `fluid-components` untuk mendapatkan seluruh galeri. Di macOS, Anda memerlukan Xcode Command Line Tools; di Windows, Anda tidak memerlukan apa pun lagi, bahkan compiler C. Proses build menggunakan cgo di macOS dan Linux, seperti proyek web, dan sebuah proyek dapat beralih ke backend khusus Go yang dapat di-build untuk macOS dan Linux dari komputer mana pun tanpa container.

Dari sana:

- [Mulai cepat](/experimental/fluidui/first-app/), untuk aplikasi pertama Anda.
- [Catatan di Go dengan FluidUI](/tutorials/05-notes-fluidui/), tutorial yang membuat aplikasi nyata langkah demi langkah.
- [Constructor](/experimental/constructor/), untuk editor visual.

## Juga tersedia di v3.2.0

- **Ponsel tidak lagi eksperimental.** Mulai rilis ini, iOS dan Android menjadi platform yang didukung. Aplikasi iOS kini menggunakan siklus hidup UIScene, sehingga dapat diluncurkan di iOS 27 [#6636](https://github.com/wailsapp/wails/pull/6636), dan halaman dengan `viewport-fit=cover` memenuhi layar [#6738](https://github.com/wailsapp/wails/pull/6738). Lihat [panduan perangkat seluler](/guides/mobile/).
- **`wails3 mcp` tidak lagi eksperimental.** Kini tersedia juga alat-alat FluidUI: agen dapat membuat proyek, menambahkan komponen, dan mengambil tangkapan layar. Lihat [Kontrol LLM](/guides/mcp-service/).
- **`wails3 update` memperbarui dirinya sendiri.** Secara otomatis, alat ini mengganti CLI yang sedang berjalan dan tetap menggunakan kanal Anda, stable atau nightly [#6702](https://github.com/wailsapp/wails/pull/6702).
- **Panggilan frontend yang mengalami panic tidak lagi menyebabkan aplikasi crash.** Sebagai gantinya, panggilan tersebut mengembalikan error [#6716](https://github.com/wailsapp/wails/pull/6716).

## Perbaikan dan peningkatan dalam rilis ini

Sejak v3.1.0, rilis ini menghadirkan **136 perbaikan, 25 fitur baru, enam peningkatan performa, dan dua perubahan penguatan keamanan**. Beberapa sorotannya:

- **Linux.** Tray yang memiliki menu tanpa tindakan klik akan membuka menu tersebut saat diklik kiri [#6687](https://github.com/wailsapp/wails/pull/6687), dan menu tray diperbarui saat `Menu.Update` [#6314](https://github.com/wailsapp/wails/pull/6314). Aplikasi tanpa bus sesi kini berjalan alih-alih keluar [#6281](https://github.com/wailsapp/wails/pull/6281), sandbox WebKit yang diblokir akan terdeteksi dan dijelaskan oleh `wails3 doctor` [#6310](https://github.com/wailsapp/wails/pull/6310), dan posisi yang ditetapkan pada jendela GTK4 tersembunyi akan diterapkan saat jendela tersebut ditampilkan [#6736](https://github.com/wailsapp/wails/pull/6736).
- **Windows.** WebView2 dapat masuk menggunakan akun Windows [#6612](https://github.com/wailsapp/wails/pull/6612), `app.SetIcon` berfungsi [#6502](https://github.com/wailsapp/wails/pull/6502), hook shutdown dijalankan saat jendela terakhir ditutup [#6507](https://github.com/wailsapp/wails/pull/6507), dan menu konteks terbuka di bawah kursor [#6335](https://github.com/wailsapp/wails/pull/6335).
- **macOS.** Pilih material latar belakang translusen dengan `Mac.TranslucentMaterial` [#6648](https://github.com/wailsapp/wails/pull/6648), dan tombol Fn/Globe kini diteruskan ke metode input sehingga fitur tahan-untuk-mendikte berfungsi [#6035](https://github.com/wailsapp/wails/pull/6035).
- **Android.** Binding menyertakan layanan Anda [#6642](https://github.com/wailsapp/wails/pull/6642), dan folder konfigurasi pengguna serta data Go berfungsi.
- **Shutdown.** Keluar dari aplikasi akan memusnahkan setiap jendela [#6615](https://github.com/wailsapp/wails/pull/6615), dan dalam mode server, hook shutdown dijalankan saat server dihentikan oleh sinyal [#6379](https://github.com/wailsapp/wails/pull/6379).
- **Aset build.** `wails3 update build-assets` mempertahankan file plist Anda sendiri [#6740](https://github.com/wailsapp/wails/pull/6740) dan tingkat eksekusi pada manifest Windows [#6731](https://github.com/wailsapp/wails/pull/6731).
- **Keamanan.** Updater menghapus kredensial saat pengalihan keluar dari HTTPS [#6715](https://github.com/wailsapp/wails/pull/6715), dan dependensi telah diperbarui untuk menangani peringatan keamanan [#6684](https://github.com/wailsapp/wails/pull/6684).

[Log perubahan](/changelog/) memuat setiap perubahan.

## Memutakhirkan

Tidak ada perubahan API yang merusak kompatibilitas dalam rilis ini, tetapi beberapa perilaku telah berubah:

- **Proyek iOS memerlukan aset build baru agar dapat diluncurkan di iOS 27.** Jalankan `wails3 update build-assets` untuk menambahkan entri scene ke `Info.plist`.
- **Aplikasi iOS Simulator kini bernama `bin/<name>-ios.app`**, sehingga tidak lagi menimpa aplikasi macOS. Perbarui semua skrip yang mengharapkan `bin/<name>.app`.
- **`wails3 generate icons` secara default menulis `build/darwin/icons.icns`**, bukan `icon.icns` [#6180](https://github.com/wailsapp/wails/pull/6180).
- **Di Linux, klik kiri pada tray tanpa tindakan klik akan membuka menunya**, dan Backspace tidak lagi memicu item Delete pada menu Edit [#6735](https://github.com/wailsapp/wails/pull/6735).
- **Tanpa bus sesi, aplikasi instans tunggal berjalan tanpa kuncinya**, sehingga dua salinan dapat berjalan [#6281](https://github.com/wailsapp/wails/pull/6281).
- **Hook shutdown kini dijalankan dalam kasus-kasus yang sebelumnya melewatinya** [#6507](https://github.com/wailsapp/wails/pull/6507), [#6379](https://github.com/wailsapp/wails/pull/6379). Pastikan hook Anda aman dijalankan dalam kasus tersebut.

## Terima kasih

Terima kasih sebesar-besarnya kepada semua orang yang berkontribusi pada rilis ini: Damon Blais, Grant Martin, DangTAnh, Julian Storer, Aloneangel20, Anguel, Caleb Jasik, catinkayak, Cyril Tovena, GeiserX, gilad-ch, HypherionSA, Ivan Mercedes, John Maguire, lethusang, Melon, Stefan, dan Yuval Meshorer. Damon, sepuluh pull request dalam satu rilis sungguh luar biasa. Terima kasih!

Terima kasih juga kepada para penguji awal yang mencoba FluidUI saat masih belum utuh dan memberi tahu kami bagian mana yang bermasalah. Dan terima kasih kepada para sponsor yang memberi kami waktu untuk membuat hal-hal seperti ini.

## Kata penutup

FluidUI adalah hal paling ambisius yang pernah kami bangun untuk Wails. Cobalah, buat sesuatu, bongkar hingga rusak, lalu sampaikan pendapat Anda kepada kami. Mari menyapa di [Discord](https://discord.gg/JDdSxwjhGf), [GitHub Discussions](https://github.com/wailsapp/wails/discussions), atau [subreddit](https://www.reddit.com/r/wails/).

Selamat menikmati!

&dash;&nbsp;Lea

NB: Jika Anda atau perusahaan Anda merasa Wails bermanfaat, mohon pertimbangkan untuk [mensponsori proyek ini](https://github.com/sponsors/leaanthony). Terima kasih!
