---
title: "Avatar"
description: "Avatar adalah gambar bundar yang mewakili seseorang atau akun. Avatar menampilkan gambar jika tersedia, dan menampilkan penggantinya, biasanya inisial, hingga gambar dimuat atau jika gambar tidak dapat dimuat."
slug: "experimental/fluidui/reference/components/avatar"
sourcePath: "experimental/fluidui/reference/components/avatar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/avatar-dark.webp?theme=dark" alt="Tiga avatar bundar berukuran semakin besar yang menampilkan inisial MK, AL, dan JR" width="233" height="71">
<img src="/assets/fluidui/reference/avatar-light.webp?theme=light" alt="Tiga avatar bundar berukuran semakin besar yang menampilkan inisial MK, AL, dan JR" width="233" height="71">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun dalam hierarki jendela yang menerima nilai tersebut.

```go
func avatarExample() fluidui.Element {
	// Without a picture an avatar shows its fallback, usually initials.
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewAvatar(fluidui.AvatarProps{Fallback: "MK"}).WithWidth(fluidui.Px(32)).WithHeight(fluidui.Px(32)),
		fluidui.NewAvatar(fluidui.AvatarProps{Fallback: "AL"}).WithWidth(fluidui.Px(40)).WithHeight(fluidui.Px(40)),
		fluidui.NewAvatar(fluidui.AvatarProps{Fallback: "JR"}).WithWidth(fluidui.Px(56)).WithHeight(fluidui.Px(56)))
}
```

## API

### NewAvatar

```go
func NewAvatar(props AvatarProps) Element
```

### AvatarProps

```go
type AvatarProps struct {
	Fallback string
	Image    *Bitmap
	// Source names a picture to load, as Widget.ImageSource does. The fallback shows
	// until it has loaded, and if it cannot.
	Source string
	Fit    ImageFit
}
```

### ImageFit

```go
type ImageFit string
```

ImageFit mengikuti properti CSS object-fit dengan object-position yang berada di tengah.

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAvatar` dengan salah satu nama di atas.
