---
title: "Penggulir pesan"
description: "Penggulir pesan menampung elemen apa pun sebagai riwayat yang dapat digulir, sehingga percakapan dapat memadukan pesan, penanda, dan balasan Markdown. Penggulir ini mempertahankan posisi pembaca saat Anda menambahkan pesan lama di awal dan mengikuti pesan terbaru saat Anda menambahkannya di akhir."
slug: "experimental/fluidui/reference/components/message-scroller"
sourcePath: "experimental/fluidui/reference/components/message-scroller.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-scroller-dark.webp?theme=dark" alt="Riwayat yang dapat digulir dengan penanda Hari Ini, diikuti pesan bergantian dari pengguna dan CI, serta bilah gulir di sebelah kanan" width="810" height="526">
<img src="/assets/fluidui/reference/message-scroller-light.webp?theme=light" alt="Riwayat yang dapat digulir dengan penanda Hari Ini, diikuti pesan bergantian dari pengguna dan CI, serta bilah gulir di sebelah kanan" width="810" height="526">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun struktur pohon jendela menerima nilai tersebut.

```go
func messageScrollerExample() fluidui.Element {
	return fluidui.NewMessageScroller(fluidui.MessageScrollerOptions{
		Padding: fluidui.AllEdges(12),
		Flex:    &fluidui.FlexStyle{Height: fluidui.Px(340)},
		Messages: []fluidui.Element{
			fluidui.NewMarker("Today", fluidui.MarkerProps{}),
			fluidui.NewMessage("Did the build finish?", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
			fluidui.NewMessage("Yes, all 214 tests passed.", fluidui.MessageProps{Author: "CI", Initials: "CI"}),
			fluidui.NewMessage("Great, can you tag a release?", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
			fluidui.NewMessage("Tagged v2.4.0 and started the publish job.", fluidui.MessageProps{Author: "CI", Initials: "CI"}),
			fluidui.NewMessage("Thank you!", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
		},
	})
}
```

## API

### NewMessageScroller

```go
func NewMessageScroller(options MessageScrollerOptions) Element
```

NewMessageScroller adalah percakapan yang mempertahankan posisi pembaca saat pesan masuk. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*MessageScroller miliknya.

### MessageScrollerOptions

```go
type MessageScrollerOptions struct {
	ID, Parent    string
	Bounds        Rect
	Flex          *FlexStyle
	Gap           float64
	Padding       Edges
	Follow        bool
	TailThreshold float64
	// MaxWidth caps the message column, centred in the scroller, so lines stay
	// readable in a wide window. Padding is inside it; the scroll area and its
	// scroll bar still span the full width. Zero means no cap.
	MaxWidth float64
	Messages []Element
	OnChange func(MessageScrollerState)
}
```

MessageScrollerOptions mengonfigurasi riwayat vertikal Elements yang dipertahankan. Secara default, riwayat dimulai dari bagian atas. Follow dimulai dari pesan terbaru dan mengikuti konten yang masuk hingga pembaca menggulir menjauh; ketika mencapai bagian akhir, pengikutan dilanjutkan. Gap secara default bernilai 12 piksel logis dan TailThreshold secara default bernilai 2.

### UI.AddMessageScroller

```go
func (ui *UI) AddMessageScroller(options MessageScrollerOptions) (*MessageScroller, error)
```

### MessageScroller

```go
type MessageScroller struct {
	// contains filtered or unexported fields
}
```

MessageScroller menambatkan penataan ulang ke pesan pertama yang terlihat. Karena itu, penambahan riwayat di awal dan perubahan ukuran mempertahankan posisi pembaca, alih-alih menambatkan setiap penataan ulang ke bagian bawah. Panggil UI.Layout setelah mengubah konten.

#### Metode

```go
func (s *MessageScroller) Append(messages ...Element) error
```

```go
func (s *MessageScroller) JumpToLatest()
```

```go
func (s *MessageScroller) Prepend(messages ...Element) error
```

```go
func (s *MessageScroller) Root() *Widget
```

```go
func (s *MessageScroller) ScrollToMessage(id string) error
```

ScrollToMessage menyelaraskan bagian atas pesan dengan area pandang jika memungkinkan. Permintaan ini juga tetap berlaku pada penataan letak berikutnya setelah penambahan di akhir atau awal.

```go
func (s *MessageScroller) SetFollow(enabled bool)
```

SetFollow mengaktifkan atau menonaktifkan pengikutan. Mengaktifkannya secara eksplisit akan berpindah ke pesan terbaru; menonaktifkannya tidak mengubah posisi baca saat ini.

```go
func (s *MessageScroller) State() MessageScrollerState
```


Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessageScroller` dengan salah satu nama di atas.
