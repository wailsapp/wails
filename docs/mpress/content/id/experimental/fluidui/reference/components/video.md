---
title: "Video"
description: "Video memutar berkas, stream, atau alamat YouTube melalui kerangka kerja media platform dan menggambar frame-nya di GPU bersama bagian jendela lainnya, dengan kontrol untuk pemutaran, lini masa, waktu, dan suara. Pemutar bawaan tersedia untuk macOS dan Linux, yang memerlukan GStreamer; pemutar ini tidak tersedia di Windows maupun iOS. Alamat YouTube memerlukan yt-dlp. Tombol layar penuh bukan salah satu kontrol default dan memerlukan callback Fullscreen agar berfungsi."
slug: "experimental/fluidui/reference/components/video"
sourcePath: "experimental/fluidui/reference/components/video.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/video-dark.webp?theme=dark" alt="Video musik Lion oleh Casi sedang diputar, dengan sederet kontrol di bawahnya: jeda, lini masa, waktu, bisukan, volume, dan layar penuh" width="828" height="505">
<img src="/assets/fluidui/reference/video-light.webp?theme=light" alt="Video musik Lion oleh Casi sedang diputar, dengan sederet kontrol di bawahnya: jeda, lini masa, waktu, bisukan, volume, dan layar penuh" width="828" height="505">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini menambahkan komponen ke `*fluidui.UI`, di bawah widget yang memiliki ID `parent`.

```go
// A video plays through the platform's media framework and is drawn with the
// rest of the window. It is added to a live UI, inside the element named parent.
func videoExample(u *fluidui.UI, parent string) error {
	// A file, a stream, or a YouTube address, which needs yt-dlp installed.
	player, err := media.Open("https://www.youtube.com/watch?v=873g5wS7ltM")
	if err != nil {
		return err
	}
	video, err := fluidui.NewVideo(player, fluidui.VideoOptions{
		Title: "Casi - Lion",
		// The classic skin keeps its controls below the picture; the floating
		// one lays them over it and hides them while the video plays.
		Skin:     fluidui.VideoSkinClassic,
		Controls: fluidui.VideoDefaultControls | fluidui.VideoFullscreen,
		Radius:   12,
	})
	if err != nil {
		player.Close()
		return err
	}
	// The player decodes away from the UI; Update brings in its newest frame, so
	// call it once a frame.
	host := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1}).ID("player").
		OnFrame(func(float64) bool { return video.Update() })
	if err := u.AddChildTree(parent, host); err != nil {
		return err
	}
	if err := video.Mount(u, &fluidui.Widget{ID: "video", Parent: "player", Flex: &fluidui.FlexStyle{Grow: 1}}); err != nil {
		return err
	}
	_ = player.SetMuted(true)
	return player.Play()
}
```

## API

### NewVideo

```go
func NewVideo(player media.Player, options VideoOptions) (*Video, error)
```

### VideoOptions

```go
type VideoOptions struct {
	Poster              *Bitmap
	ReducedTransparency bool
	Skin                VideoSkin
	Title               string
	TextTracks          []VideoTextTrack
	Chapters            []media.Cue
	// FullscreenActive allows the control to reflect host/OS fullscreen changes.
	FullscreenActive func() bool
	// PictureInPicture is offered only when the host implements it.
	PictureInPicture func()

	// Controls is a bitmask; zero intentionally shows the picture only.
	Controls VideoControls
	Fit      ImageFit
	Radius   float64
	// Fullscreen belongs to the host application; nil disables that control.
	Fullscreen func()
	OnError    func(error)
}
```

### VideoControls

```go
type VideoControls uint8
```

```go
const (
	VideoPlayPause VideoControls = 1 << iota
	VideoTimeline
	VideoTime
	VideoMute
	VideoVolume
	VideoFullscreen
	VideoDefaultControls = VideoPlayPause | VideoTimeline | VideoTime | VideoMute | VideoVolume
)
```

### VideoSkin

```go
type VideoSkin uint8
```

```go
const (
	VideoSkinClassic VideoSkin = iota
	VideoSkinFloating
)
```

### Video

```go
type Video struct {
	// contains filtered or unexported fields
}
```

Video menyusun widget biasa di sekitar pemutar native yang dapat diganti. Semua metode berjalan pada goroutine UI/render. NewVideo hanya mengalihkan kepemilikan pemutar jika berhasil; Close melepaskan pemutar dan presenter. Panggil Update pada setiap tick UI dan gunakan nilai kembaliannya untuk menginvalidasi renderer sesuai permintaan.

#### Metode

```go
func (v *Video) Bind(ui *UI) error
```

Bind menghubungkan pembaruan status ke rekaman widget yang disalin oleh AddTree atau Replace. Panggil kembali setelah mengganti tree. Validasi tidak mengubah binding yang sudah ada.

```go
func (v *Video) Err() error
```

```go
func (v *Video) Load(source string) error
```

Load mengganti sumber dan menghapus gambar yang dipertahankan. Pemutaran dimulai dalam keadaan dijeda; pemanggil dapat secara eksplisit menjalankan Play melalui kontrol atau pemutar.

```go
func (v *Video) Mount(ui *UI, root *Widget) error
```

Mount menambahkan dan mengikat komponen dalam satu operasi. root menyediakan ID, parent, dan tata letaknya; komponen menggunakan tata letak flex kolom. Jika validasi gagal, UI, definisi root, dan binding sebelumnya tetap tidak berubah.

```go
func (v *Video) State() media.State
```

```go
func (v *Video) Widgets(id, parent string) []*Widget
```

Widgets mengembalikan satu tree video yang dapat di-mount. Atur posisi/ukuran root sebelum AddTree, lalu panggil Bind agar pemutaran memperbarui salinan yang telah di-mount. Mount menggabungkan langkah-langkah tersebut untuk penggunaan biasa. Satu Video memiliki satu tree kontrol; tampilan lain memerlukan Video lain. Kontrol menggunakan perilaku standar untuk fokus, papan ketik, tooltip, dan slider.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVideo` dengan salah satu nama di atas.
