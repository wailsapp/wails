---
title: "Gambar"
description: "Gambar menampilkan bitmap atau SVG, baik dari memori maupun yang dimuat di latar belakang dari suatu path atau URL data:image. Secara default, hanya berkas di bawah direktori kerja yang dapat dimuat dan tidak ada yang diunduh; UI.SetImageLoader mengubah perilaku tersebut. SVG digambar sebagai vektor pada ukuran berapa pun dan menjalankan animasi CSS-nya saat ditampilkan, dengan mengulang animasi yang diatur untuk berulang. Fit menentukan cara gambar mengisi kotaknya, sedangkan Radius membulatkan sudutnya."
slug: "experimental/fluidui/reference/components/image"
sourcePath: "experimental/fluidui/reference/components/image.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-dark.webp?theme=dark" alt="Gambar gradien biru, ungu, dan hijau kebiruan yang digambar dua kali dengan sudut membulat, sekali sebagai persegi panjang 16:9 yang lebar dan sekali sebagai persegi, keduanya dipangkas agar memenuhi bidang, dengan SVG berupa lingkaran ungu berisi tanda centang putih di sampingnya" width="722" height="244">
<img src="/assets/fluidui/reference/image-light.webp?theme=light" alt="Gambar gradien biru, ungu, dan hijau kebiruan yang digambar dua kali dengan sudut membulat, sekali sebagai persegi panjang 16:9 yang lebar dan sekali sebagai persegi, keduanya dipangkas agar memenuhi bidang, dengan SVG berupa lingkaran ungu berisi tanda centang putih di sampingnya" width="722" height="244">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func imageExample() fluidui.Element {
	// Any image.Image becomes a Bitmap. fluidui.LoadBitmap reads one from a file, and
	// ImageProps.Source loads one in the background by path or data:image URL.
	canvas := image.NewRGBA(image.Rect(0, 0, 320, 180))
	for y := range 180 {
		for x := range 320 {
			canvas.Set(x, y, color.NRGBA{R: uint8(40 + x/3), G: uint8(90 + y/2), B: 200, A: 255})
		}
	}
	photo, _ := fluidui.NewBitmap(canvas)
	// An SVG draws as a vector, so it stays sharp at any size.
	tick, _ := fluidui.DecodeSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48">
		<circle cx="24" cy="24" r="22" fill="#6d4aff"/>
		<path d="M14 25l7 7 13-15" fill="none" stroke="#fff" stroke-width="4"/>
	</svg>`))
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter},
		fluidui.NewImage(fluidui.ImageProps{Image: photo, Fit: fluidui.ImageCover, Radius: 12}).
			WithWidth(fluidui.Px(240)).WithHeight(fluidui.Px(135)),
		fluidui.NewImage(fluidui.ImageProps{Image: photo, Fit: fluidui.ImageCover, Radius: 12}).
			WithWidth(fluidui.Px(135)).WithHeight(fluidui.Px(135)),
		fluidui.NewImage(fluidui.ImageProps{Image: tick, Fit: fluidui.ImageContain}).
			WithWidth(fluidui.Px(72)).WithHeight(fluidui.Px(72)))
}
```

## API

### NewImage

```go
func NewImage(props ImageProps) Element
```

NewImage menampilkan gambar: bitmap atau SVG, yang digambar sebagai vektor dan menjalankan animasi CSS-nya. Berikan Image atau Source untuk dimuat di latar belakang, lalu atur ukurannya dengan gaya flex; Fit menentukan cara gambar mengisi kotak tersebut.

### ImageProps

```go
type ImageProps struct {
	Image *Bitmap
	// Source names a picture to load, off the UI thread, as Widget.ImageSource does.
	// Image shows until it has loaded, and a placeholder if there is none.
	Source string
	Fit    ImageFit
	Radius float64
}
```

ImageProps menentukan apa yang ditampilkan oleh gambar. SVG (lihat DecodeSVG, atau gunakan Source yang berakhiran .svg maupun URL data:image/svg+xml) digambar sebagai vektor pada ukuran berapa pun dan menjalankan animasi CSS-nya sejak pertama kali ditampilkan, sebanyak jumlah pengulangan yang ditentukan oleh masing-masing animasi, atau menampilkan keadaan akhirnya saat pengurangan gerakan diaktifkan. currentColor di dalamnya adalah warna latar depan tema.

### ImageFit

```go
type ImageFit string
```

ImageFit mengikuti object-fit CSS dengan object-position di tengah.

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

### NewBitmap

```go
func NewBitmap(source image.Image) (*Bitmap, error)
```

### LoadBitmap

```go
func LoadBitmap(path string) (*Bitmap, error)
```

### DecodeBitmap

```go
func DecodeBitmap(reader io.Reader) (*Bitmap, error)
```

DecodeBitmap mendukung PNG, JPEG, GIF (bingkai pertamanya), dan SVG (lihat DecodeSVG), serta format yang didaftarkan aplikasi dengan image.RegisterFormat.

### DecodeSVG

```go
func DecodeSVG(data []byte) (*Bitmap, error)
```

DecodeSVG membaca SVG menjadi bitmap yang digambar sebagai vektor pada ukuran apa pun dan memutar animasi CSS-nya saat ditampilkan oleh gambar. Size-nya adalah lebar dan tinggi SVG, atau lebar dan tinggi viewBox-nya. Pixels-nya adalah gambar akhir pada ukuran tersebut.

### Bitmap

```go
type Bitmap struct {
	// contains filtered or unexported fields
}
```

Bitmap adalah salinan piksel hasil dekode yang tidak dapat diubah. Bagikan bitmap ke berbagai widget dan perender; bitmap tidak memiliki sumber daya native dan tidak memerlukan pemanggilan Close.

#### Metode

```go
func (b *Bitmap) Pixels() *image.RGBA
```

Pixels adalah gambar hasil dekode milik bitmap untuk backend penggambaran. Data ini digunakan bersama dan tidak boleh diubah.

```go
func (b *Bitmap) Size() (width, height int)
```


Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImage` dengan salah satu nama di atas.
