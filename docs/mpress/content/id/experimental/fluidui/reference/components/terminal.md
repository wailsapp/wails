---
title: "Terminal"
description: "Terminal menampilkan keluaran program baris perintah, lengkap dengan warna, pergerakan kursor, dan riwayat gulir, serta mengirim penekanan tombol pengguna ke kode Anda. Terminal tidak memulai proses: Anda menghubungkannya ke terminal semu milik Anda sendiri."
slug: "experimental/fluidui/reference/components/terminal"
sourcePath: "experimental/fluidui/reference/components/terminal.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/terminal-dark.webp?theme=dark" alt="Tombol Jalankan pengujian di atas terminal dengan prompt hijau, perintah go test, satu baris paket yang lulus, satu baris dengan FAIL berwarna merah, dan prompt baru" width="408" height="399">
<img src="/assets/fluidui/reference/terminal-light.webp?theme=light" alt="Tombol Jalankan pengujian di atas terminal dengan prompt hijau, perintah go test, satu baris paket yang lulus, satu baris dengan FAIL berwarna merah, dan prompt baru" width="408" height="399">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun dalam pohon jendela yang menerima nilai tersebut.

```go
func terminalExample() fluidui.Element {
	var term *fluidui.Terminal
	run := func() {
		// A terminal takes the bytes a program prints, escape codes included.
		// Write only works once the terminal is on screen, so do it from an event.
		_ = term.Clear()
		_, _ = term.Write([]byte("\x1b[32m$\x1b[0m go test ./...\r\n" +
			"ok    app/config  0.012s\r\n" +
			"\x1b[31mFAIL\x1b[0m  app/server  0.140s\r\n" +
			"\x1b[32m$\x1b[0m "))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Run tests", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: run}).ID("run"),
		fluidui.NewTerminal(fluidui.TerminalOptions{
			Columns: 44,
			Rows:    5,
			// Connect OnInput to your own process or PTY.
			OnInput: func(keys string) { _, _ = term.Write([]byte(keys)) },
		}).Into(&term))
}
```

## API

### NewTerminal

```go
func NewTerminal(options TerminalOptions) Element
```

NewTerminal adalah terminal yang dapat digulir. \*Terminal miliknya, yang diakses dengan Into, mengimplementasikan io.Writer dan menerima urutan escape ANSI yang terbagi dalam beberapa operasi tulis. Options.ID diganti dengan id.

### TerminalOptions

```go
type TerminalOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Columns    int
	Rows       int
	Scrollback int
	FontSize   float64
	// PauseFollow keeps the current scroll position when new output arrives.
	// By default output follows the newest line.
	PauseFollow bool
	// OnInput receives typed characters and terminal key sequences when the
	// terminal is focused. Connect it to the input side of an application-owned
	// PTY or process session.
	OnInput func(string)
	// OnLocalEchoChanged tells the PTY owner whether typed characters should be
	// echoed locally. Apply the value to the PTY's echo setting so SRM mode 12
	// does not display each input character twice.
	OnLocalEchoChanged func(enabled bool)
	// OnResponse receives replies to terminal capability and cursor-position
	// queries from the connected application.
	OnResponse func(string)
	// OnResize is called when a terminal control sequence changes the cell
	// geometry, such as DEC private mode 3 (80/132-column mode). Applications
	// connected to a PTY should apply the reported size to the PTY.
	OnResize func(columns, rows int)
	// Answerback is sent to the host when it transmits ENQ (Ctrl-E). The
	// default is empty, matching terminals without a configured answerback.
	Answerback string
	// OnTitle receives window-title changes requested with OSC 0 or OSC 2.
	OnTitle func(string)
	// OnLink receives a URI when the user clicks text marked with OSC 8. The
	// application decides whether and how to open the URI.
	OnLink func(string)
	// Theme overrides the inherited UI palette. The value is copied.
	Theme *TerminalTheme
}
```

TerminalOptions mengonfigurasi terminal native yang dapat digulir. Komponen merender keluaran yang ditulis melalui Terminal.Write; komponen ini tidak menjalankan proses atau memiliki PTY. Panggil Resize saat geometri PTY yang terhubung berubah.

### UI.AddTerminal

```go
func (ui *UI) AddTerminal(options TerminalOptions) (*Terminal, error)
```

AddTerminal menambahkan terminal yang dapat digulir ke UI retained. Komponen yang dikembalikan mengimplementasikan io.Writer dan dapat menerima potongan data arbitrer, termasuk urutan escape ANSI yang terbagi di antara pemanggilan Write berturut-turut.

### Terminal

```go
type Terminal struct {
	// contains filtered or unexported fields
}
```

Terminal adalah komponen terminal ANSI retained. Panggil Write dan SendInput dari goroutine UI. Layar, posisi kursor, dan offset gulirnya tetap dipertahankan saat digambar ulang dan ketika tema aktif berubah.

#### Metode

```go
func (t *Terminal) Clear() error
```

Clear mengosongkan riwayat gulir dan mengembalikan kursor ke posisi awal tanpa mengubah gaya SGR-nya, sesuai dengan urutan terminal umum CSI 2J + home.

```go
func (t *Terminal) CopySelection() bool
```

CopySelection menyalin sel terminal yang dipilih ke papan klip host. Metode ini mengembalikan false jika tidak ada pilihan yang tidak kosong atau dukungan papan klip tidak tersedia.

```go
func (t *Terminal) Resize(columns, rows int) error
```

Resize mengubah geometri sel terminal sambil mempertahankan teks yang terlihat. Jumlah kolom dan baris harus positif dan tetap berada dalam batas memori komponen.

```go
func (t *Terminal) Root() *Widget
```

Root mengembalikan widget area gulir terminal untuk komposisi dan pencarian.

```go
func (t *Terminal) SendInput(data string) error
```

SendInput menulis byte ke penangan masukan aplikasi. Metode ini berguna untuk meneruskan penempelan, laporan tetikus, atau masukan lain yang bukan peristiwa tombol.

```go
func (t *Terminal) SendPaste(text string) error
```

SendPaste meneruskan teks yang ditempel menggunakan penanda bracketed paste ketika aplikasi yang terhubung telah mengaktifkan mode terminal tersebut.

```go
func (t *Terminal) SetFollowOutput(follow bool) error
```

SetFollowOutput mengatur apakah keluaran yang masuk mempertahankan tampilan pada bagian akhir.

```go
func (t *Terminal) SetTheme(theme *TerminalTheme) error
```

SetTheme mengganti palet khusus. Berikan nil untuk mewarisi tema UI yang aktif. Nilai yang diberikan akan disalin, sehingga mutasi berikutnya oleh pemanggil tidak memengaruhi terminal.

```go
func (t *Terminal) Write(p []byte) (int, error)
```

Write memproses teks UTF-8 dan urutan kontrol ANSI. ISO-2022 ESC %@ dan ESC % G mengalihkan pengodean masukan antara ISO-8859-1 dan UTF-8. Rendisi SGR mendukung warna standar dan cerah, warna 256-color dan truecolor untuk latar depan/latar belakang, serta gaya tebal, samar, miring, garis bawah, invers, dan coret. Urutan pergerakan kursor, penghapusan baris/layar, penyisipan/penghapusan, dan pengguliran memperbarui buffer.

```go
func (t *Terminal) WriteImage(bitmap *Bitmap) error
```

WriteImage menyisipkan gambar pada posisi keluaran saat ini dan mencadangkan baris riwayat gulir untuk gambar tersebut, sehingga teks berikutnya berlanjut di bawah gambar.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTerminal` dengan salah satu nama di atas.
