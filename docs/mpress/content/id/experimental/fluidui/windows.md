---
title: "Jendela"
description: "Jendela kedua, tampilan jendela, penggunaan jendela web dan FluidUI secara bersamaan, serta hal-hal di luar jendela: menu, baki sistem, dialog, dan notifikasi."
slug: "experimental/fluidui/windows"
sourcePath: "experimental/fluidui/windows.md"
---

## Jendela kedua

Jendela kedua dibuat dengan pemanggilan kedua. Setiap jendela memiliki widget dan ID-nya sendiri, sedangkan properti yang diikat oleh dua jendela memiliki nilai yang sama di keduanya. Ganti `main.go` dengan ini:

<!-- compile: windows -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	pressed := fluidui.NewProperty(0)
	total := fluidui.Computed(pressed, func(n int) string { return fmt.Sprint("Pressed ", n, " times") })

	app := application.New(application.Options{
		Name: "Windows",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Button", Width: 300, Height: 200,
		Content: window.Content(func() fluidui.Element {
			return fluidui.FlexColumn(
				fluidui.Button("Press").Do(func() error {
					pressed.Set(pressed.Get() + 1)
					return nil
				}),
				fluidui.Button("One more window").Do(func() error {
					app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
						Title: "Another", Width: 240, Height: 120,
						Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(total).Padding(24) }),
					})
					return nil
				}),
			).Padding(24).Gap(12)
		}),
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Total", Width: 240, Height: 120,
		Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(total).Padding(24) }),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/windows-light.webp" dark="/assets/fluidui/windows-dark.webp" alt="Jendela pertama, dengan Press dan One more window" expand}

### Membuka dan menemukan jendela

`NewFluidUIWindow` berfungsi sebelum `app.Run` dan kapan saja sesudahnya, seperti yang ditunjukkan tombol **One more window**. Nilai yang dikembalikannya adalah jendela Wails, sehingga `SetTitle`, `Close`, dan seluruh API lainnya tersedia seperti pada jendela Wails mana pun, serta `app.Window.GetByName` dan `GetAll` dapat menemukannya. Berikan `Name` agar jendela dapat dicari berdasarkan nilai tersebut. `FluidUIWindowOptions` memiliki bidang-bidang dari `WebviewWindowOptions` yang tidak memerlukan halaman web, dengan nama dan nilai default yang sama: `MinWidth`, `X`, `Frameless`, `Mac`, dan seterusnya. Ukuran default Wails adalah 800 × 600. `Width` dan `Height` merupakan ukuran konten pada setiap sistem, sesuai cara Constructor menggambarnya: di Windows, ukuran jendela web view mencakup bingkainya, sehingga jendela FluidUI dibuka lebih besar sebesar ukuran bingkai dan bilah judulnya.

### Menyesuaikan ukuran dengan konten

Untuk menyesuaikan ukuran jendela dengan isinya, tetapkan `SizeToContent: true` dan jangan tentukan ukurannya. Jendela dibuka dengan ukuran tersebut, tanpa sesuatu yang terlihat pada ukuran lain, dan bilah judul mengelilinginya. `Width` tetap pada ukuran yang ditentukan dan tingginya dihitung, sehingga teks dari `fluidui.Text` atau `fluidui.NewTypography` terbungkus pada ukuran tersebut, kecuali jika `.Truncate()` mempertahankannya dalam satu baris. `MinWidth` dan opsi sejenis membatasi hasilnya, dan ukurannya disesuaikan agar muat di layar. Penyesuaian ini terjadi sekali saat jendela dibuka, sehingga setelah itu ukuran jendela dapat diubah seperti biasa. Daftar meminta ruang untuk baris-barisnya hingga setinggi 400 piksel, sedangkan halaman yang hanya berisi `Grow` tidak memiliki ukuran yang dapat diminta sehingga menggunakan ukuran default.

## Memberikan latar belakang

Setiap elemen dapat diberi warna, gradien, atau gambar di belakangnya dalam satu baris, dan warna tema mengikuti mode terang dan gelap. [Latar belakang](/experimental/fluidui/backgrounds/) menyediakan program lengkap dan seluruh informasi lainnya tentang latar belakang.

## Tampilan jendela

Bagian lain dari `FluidUIWindowOptions` berfungsi seperti pada jendela web, dengan beberapa hal yang perlu diketahui.

### Memindahkan jendela

Jendela tanpa bilah judul yang dapat diseret, atau dengan bilah judul tersembunyi, dipindahkan melalui bagian yang Anda tandai: panggil `.WindowDrag()` pada sebuah elemen, seperti yang dilakukan `--wails-draggable` pada halaman web. Kontrol di dalam elemen tersebut tetap berfungsi, dan mengekliknya dua kali menghasilkan tindakan yang sama seperti mengeklik dua kali bilah judul pada platform tersebut. Di macOS, bilah judul inset yang tersembunyi menempatkan tombol lampu lalu lintas di atas konten Anda seperti pada web, jadi sisakan ruang untuknya: sekitar 28 piksel di bagian atas, atau 52 jika menggunakan bilah alat. `titlebar` milik sebuah view memiliki fungsi yang sama.

### Jendela tembus pandang

Di Windows dan Linux, jendela tembus pandang menggunakan `BackgroundType:
application.BackgroundTypeTranslucent` atau `Transparent`, sedangkan di Windows
`Windows.BackdropType` memilih Mica atau Acrylic. Di macOS, `BackgroundType` bukanlah yang menentukan:
`Mac.Backdrop`, yang dapat berupa Liquid Glass, membuat jendela menjadi tembus pandang. Halaman tidak lagi dicat sehingga latar belakang terlihat, sementara widget dan teks Anda digambar di atasnya seperti biasa. Ini adalah `Background` milik tema: properti tersebut dikosongkan kecuali tema Anda memberinya transparansi tersendiri, yang kemudian memberi rona pada latar belakang. Cat bagian yang harus tetap solid, seperti area konten, dengan `fluidui.ColorCard`.

### Bilah samping

`fluidui.NewSidebar` dibuat dengan cara yang sama, dan templat `fluid-sidebar` adalah jendela dengan tata letak seperti ini. Setiap sistem menerapkannya dengan caranya sendiri. Gambar ditampilkan di atas latar belakang yang ramai agar efek buramnya terlihat: tajam di sekeliling jendela dan lembut di bawah bilah samping.

@tabs{sync-key="platform"}
[macOS]
Jendela translusen menggunakan efek kaca buram milik sistem, dan bilah samping dikosongkan agar kaca tersebut menjadi bilah samping, seperti pada Finder.

@image{src="/assets/fluidui/sidebar-macos.webp" alt="Templat fluid-sidebar di macOS di atas garis-garis cerah, lingkaran, dan bidang berpola kotak-kotak: semuanya tampak tajam di sekeliling jendela dan menjadi bentuk berwarna lembut di bawah bilah samping berkaca buram, di bawah tombol lampu lalu lintas, di samping area konten solid" expand}

[Windows]
Jendela translusen menggunakan efek kaca buram sistem, yaitu Mica, dan bilah samping dikosongkan agar kaca tersebut menjadi bilah samping. Mica mengambil warnanya dari gambar desktop, bukan dari jendela di belakangnya, seperti yang dilakukan aplikasi Settings milik sistem.

@image{src="/assets/fluidui/sidebar-windows.webp" alt="Templat fluid-sidebar di Windows 11: bilah samping dan bilah judul menggunakan Mica, dengan rona samar dari gambar desktop, di samping area konten putih" expand}

[Linux]
Jendela translusen meminta compositor untuk memburamkan tampilan di belakangnya, dan bilah samping menampilkan rona warnanya di atas efek buram tersebut. KDE Plasma menerapkan pemburaman dengan GTK 4.24 atau yang lebih baru, seperti yang telah kami lihat pada Plasma 6.8. GNOME dan sesi X11 tidak menerapkannya; pada keduanya, bilah samping menggunakan rona lebih kuat yang membuat desktop terlihat samar. Berikut tampilannya di KDE Plasma:

@image{src="/assets/fluidui/sidebar-kde.webp" alt="Templat fluid-sidebar di KDE Plasma di atas garis-garis cerah, lingkaran, dan bidang berpola kotak-kotak: semuanya tampak tajam di sekeliling jendela dan diburamkan menjadi sapuan lembut di bawah bilah samping, di samping area konten solid" expand}

@end

### Penjatuhan berkas

Dengan `EnableFileDrop: true`, jendela menerima berkas yang diseret dari pengelola berkas sistem. `OnFileDrop` pada sebuah elemen mendeteksi apa yang dijatuhkan di atasnya, sedangkan `WindowFilesDropped` pada jendela mendeteksi setiap penjatuhan, dengan ID elemen tersedia di `DropTargetDetails`.

### Opsi yang tidak berpengaruh

Opsi yang tidak memiliki arti di sini menyatakannya dalam log alih-alih tidak melakukan apa pun secara diam-diam; demikian pula pemanggilan seperti `ExecJS`.

| Opsi | Pada jendela FluidUI |
| --- | --- |
| `Mac.Backdrop`, `DisableShadow`, `CornerRadius`, `TitleBar`, `Appearance`, `InvisibleTitleBarHeight`, `WindowLevel`, `CollectionBehavior`, `TabbingMode`, `LiquidGlass`, `WindowClass`, `PanelPreferences` | Berfungsi. Jendela tanpa bingkai memiliki sudut siku-siku kecuali jika Anda menetapkan `CornerRadius`, sedangkan jendela web memiliki sudut membulat |
| `Mac.WebviewPreferences`, `Mac.EnableFraudulentWebsiteWarnings` | Khusus web |
| `Windows.BackdropType`, `DisableIcon`, `Theme`, `CustomTheme`, `DisableFramelessWindowDecorations`, `WindowMask`, `HiddenOnTaskbar`, `Menu`, `DisableMenu`, `ExStyle`, `WindowDidMoveDebounceMS` | Berfungsi |
| `Windows.NonClientRegionSupport`, `WebView2CompositionHosting`, `EnableSwipeGestures`, `Permissions`, `GeneralAutofillEnabled`, `PasswordAutosaveEnabled` | Khusus web |
| `Linux.Menu`, `MenuStyle` | Berfungsi |
| `Linux.WebviewGpuPolicy` | Khusus web |
| `Linux.Icon`, `WindowIsTranslucent`, `WindowDidMoveDebounceMS` | Saat ini tidak berpengaruh pada jendela Linux mana pun: gunakan ikon aplikasi dan `BackgroundType` |

## Menggunakan jendela web dan FluidUI secara bersamaan

Jendela web dapat berada di samping jendela-jendela ini. `app.Window.NewWithOptions` membukanya dalam aplikasi yang sama, `app.Event.Emit` dapat mengakses keduanya, dan `app.Event.On` mendeteksi keduanya. Pemanggilan yang memerlukan halaman web, seperti `ExecJS` atau `SetURL`, tidak berpengaruh pada jendela FluidUI dan mencatat peringatan dalam log.

## Di luar jendela

Semua yang berada di sekitar jendela merupakan bagian dari Wails, sehingga dokumentasi Wails berlaku. Berikut program lengkap dengan dialog konfirmasi, pintasan, menu, ikon baki sistem, dan pemilih berkas:

<!-- compile: beyond -->
```go
package main

import (
	"log"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	chosen := fluidui.NewProperty("No file chosen")
	asking := fluidui.NewProperty(false)
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})

	// A file picker waits for an answer, so it runs in an action.
	choose := func() error {
		path, err := app.Dialog.OpenFile().SetTitle("Open a note").
			AttachToWindow(app.Window.Current()).PromptForSingleSelection()
		if err == nil && path != "" {
			chosen.Set(path)
		}
		return err
	}

	// CloseTarget and CancelID name these, so they have IDs.
	const (
		confirmDialog = "confirm"
		keepButton    = "keep"
	)

	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(chosen).Muted(),
			fluidui.Button("Open").Do(choose),
			fluidui.Button("Delete").Variant(fluidui.Outline).OnClick(func() { asking.Set(true) }),
			fluidui.AlertDialog(
				fluidui.FlexRow(
					fluidui.Button("Keep").ID(keepButton).Variant(fluidui.Outline).CloseTarget(confirmDialog),
					fluidui.Button("Delete").CloseTarget(confirmDialog).
						OnClick(func() { chosen.Set("No file chosen") }),
				),
			).ID(confirmDialog).Title("Forget this file?").Description("The file stays where it is.").
				CancelID(keepButton).BindOpen(asking),
		).Padding(24).Gap(12)
	}

	// CmdOrCtrl is Command on macOS and Control elsewhere.
	app.KeyBinding.Add("CmdOrCtrl+K", func(application.Window) { asking.Set(true) })

	menu := app.Menu.New()
	if runtime.GOOS == "darwin" {
		menu.AddRole(application.AppMenu)
	}
	menu.AddSubmenu("File").Add("Forget").SetAccelerator("CmdOrCtrl+D").
		OnClick(func(*application.Context) { asking.Set(true) })
	app.Menu.Set(menu)

	tray := app.SystemTray.New()
	tray.SetLabel("Notes")
	tray.SetMenu(menu)

	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", UseApplicationMenu: true,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/beyond-light.webp" dark="/assets/fluidui/beyond-dark.webp" alt="Dialog konfirmasi Forget this file?, dengan Keep dan Delete, di atas jendela" expand}

### Dialog, menu, dan tombol keyboard

Satu-satunya baris dalam `AlertDialog` menjadi footernya, dan `CancelID` adalah tombol yang menerima fokus sehingga Enter tidak mengonfirmasi. `Dialog` menumpuk elemen anaknya dan menggunakan baris tombol terakhir sebagai footer. `UseApplicationMenu` menempatkan menu dari `app.Menu.Set` pada jendela di Windows dan Linux, seperti pada jendela web; di macOS, menu memang berada di bagian atas layar. `KeyBinding` berfungsi di mana pun dalam jendela: `UI.OnKey` mendeteksi tombol keyboard terlebih dahulu, sedangkan masukan yang diketik oleh bidang yang sedang fokus dikirim ke bidang tersebut. Dialog yang menunggu jawaban harus ditempatkan dalam sebuah action, dan `AttachToWindow` menjaganya tetap berada di atas jendela pada Linux. Ikon baki sistem juga dapat membuka jendela FluidUI dengan `tray.AttachWindow`.

### Mengikat judul dialog

Judul yang bergantung pada pilihan pengguna mengikuti sebuah properti dengan `BindTitle`, dan `BindDescription` melakukan hal yang sama untuk baris di bawahnya. Keduanya berfungsi satu arah pada `Dialog`, `AlertDialog`, `Sheet`, `Popover`, dan kartu saat kursor diarahkan ke atasnya; jika elemen tersebut sedang terbuka, perubahan langsung ditampilkan:

```go
name := fluidui.NewProperty("gaming-pc")
title := fluidui.Computed(name, func(n string) string { return "Remove " + n + "?" })

fluidui.AlertDialog(keep, remove).BindTitle(title).CancelID(keepButton).BindOpen(asking)
```

Jenis elemen lainnya menolak keduanya, sebagaimana `BindText` menolak elemen yang tidak memiliki teks.

### Layanan

Service ditempatkan di `application.Options` seperti pada aplikasi Wails lainnya, dengan
`Services: []application.Service{application.NewService(&Store{})}`, lalu dimulai dan dihentikan bersama aplikasi. Go di dalam jendela dapat memanggilnya secara langsung, sehingga service tersebut tersedia untuk jendela web di sebelahnya atau untuk berbagi siklus hidup.

### Mematikan aplikasi di macOS

Di macOS, `app.Run` tidak kembali saat aplikasi ditutup, jadi tutup apa pun yang dibuka oleh `main` menggunakan `OnShutdown`, bukan `defer`. Pada saat itu, penyimpanan dari `fluidui.Keep` dan tindakan yang mengantre sudah selesai, atau setidaknya telah diberi waktu beberapa detik untuk selesai:

```go
app := application.New(application.Options{
	Name:       "Notes",
	Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	OnShutdown: func() { db.Close() },
})
```

Berikutnya: [Tema dan skin](/experimental/fluidui/themes/).
