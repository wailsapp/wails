---
title: "Perbandingan gambar"
description: "Perbandingan gambar menumpuk dua gambar berukuran sama, dengan pemisah yang dapat diseret pengguna untuk menampilkan salah satunya. Komponen ini cocok untuk gambar sebelum dan sesudah, dan pemisahnya juga dapat dioperasikan dengan tombol panah."
slug: "experimental/fluidui/reference/components/image-comparison"
sourcePath: "experimental/fluidui/reference/components/image-comparison.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-comparison-dark.webp?theme=dark" alt="Lanskap yang digambar dua kali, dengan warna sejuk di sebelah kiri pemisah vertikal dan warna hangat di sebelah kanan, label Asli dan Bergradasi di sudut-sudutnya, serta gagang bundar pada pemisah" width="828" height="364">
<img src="/assets/fluidui/reference/image-comparison-light.webp?theme=light" alt="Lanskap yang digambar dua kali, dengan warna sejuk di sebelah kiri pemisah vertikal dan warna hangat di sebelah kanan, label Asli dan Bergradasi di sudut-sudutnya, serta gagang bundar pada pemisah" width="828" height="364">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada pohon jendela yang menerima nilai tersebut.

```go
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// sampleScene draws a sky, a sun and a hill, in cool or warm colours.
func sampleScene(warm bool) *fluidui.Bitmap {
	sky, sun, hill := color.NRGBA{R: 0x7f, G: 0x9c, B: 0xb8, A: 255}, color.NRGBA{R: 0xf6, G: 0xd8, B: 0xa8, A: 255}, color.NRGBA{R: 0x32, G: 0x4b, B: 0x64, A: 255}
	if warm {
		sky, sun, hill = color.NRGBA{R: 0xe1, G: 0x9a, B: 0x68, A: 255}, color.NRGBA{R: 0xff, G: 0xe4, B: 0xaa, A: 255}, color.NRGBA{R: 0x7c, G: 0x45, B: 0x40, A: 255}
	}
	img := image.NewNRGBA(image.Rect(0, 0, 320, 180))
	draw.Draw(img, img.Bounds(), image.NewUniform(sky), image.Point{}, draw.Src)
	for y := 0; y < 180; y++ {
		for x := 0; x < 320; x++ {
			dx, dy := x-238, y-48
			switch {
			case dx*dx+dy*dy < 23*23:
				img.SetNRGBA(x, y, sun)
			case y > 120+abs(x-96)/3:
				img.SetNRGBA(x, y, hill)
			}
		}
	}
	bitmap, err := fluidui.NewBitmap(img)
	if err != nil {
		panic(fmt.Sprint("sample scene: ", err))
	}
	return bitmap
}

func imageComparisonExample() fluidui.Element {
	// In an app, load photos with fluidui.LoadBitmap; here two drawings stand in for them.
	original, graded := sampleScene(false), sampleScene(true)
	return fluidui.NewImageComparison(fluidui.ImageComparisonProps{
		Label:    "Colour grade",
		Before:   fluidui.ImageComparisonImage{Bitmap: original, Label: "Original"},
		After:    fluidui.ImageComparisonImage{Bitmap: graded, Label: "Graded"},
		Position: 45,
		Height:   220,
	})
}
```

## API

### NewImageComparison

```go
func NewImageComparison(props ImageComparisonProps) Element
```

NewImageComparison menyusun dua tampilan bitmap yang sejajar di belakang satu pemisah berbasis slider. Kedua gambar dipotong ke persegi panjang tujuan yang sama agar tetap sejajar ketika komponen atau gambarnya memiliki rasio aspek berbeda. Jika salah satu sisi tidak tersedia, sedang dimuat, atau gagal dimuat, gambar yang tersedia akan ditampilkan secara utuh dan pemisah dinonaktifkan. Gunakan Into untuk mengakses \*ImageComparison miliknya.

### ImageComparisonProps

```go
type ImageComparisonProps struct {
	Label    string
	Before   ImageComparisonImage
	After    ImageComparisonImage
	Position float64
	Step     float64
	Fit      ImageFit
	Height   float64
	OnChange func(float64)
}
```

ImageComparisonProps mengonfigurasi perbandingan gambar sebelum/sesudah yang dipertahankan. Before dan After digambar dengan geometri yang identik dan ImageFit yang dipilih.

Position adalah persentase perbandingan yang ditampilkan oleh Before, yang dibatasi ke \[0, 100]. Nilai nol dimulai pada 0 (hanya gambar After yang ditampilkan); gunakan 50 untuk pembagian yang sama rata. Nilainya dapat diubah dengan penunjuk, tombol panah, Home, End, pengontrol yang dikembalikan, atau tindakan penambahan/pengurangan aksesibilitas. Nilai default Step adalah 1 poin persentase.

Nilai default Fit adalah ImageCover. Nilai default Height adalah 220 piksel logis. Label adalah nama aksesibel grup dan menjadi prefiks nama pemisah. Pemisah merupakan slider sebenarnya, sehingga simpul aksesibelnya mengekspos rentang 0..100 dan nilai terformat seperti "40% Sebelum / 60% Sesudah".

OnChange dijalankan pada goroutine UI setiap kali Position berubah.

### ImageComparisonImage

```go
type ImageComparisonImage struct {
	Bitmap  *Bitmap
	Label   string
	Loading bool
	Error   string
}
```

ImageComparisonImage adalah salah satu sisi perbandingan gambar. Bitmap merupakan aset imutabel milik aplikasi. Label memberi nama pada sisi tersebut dan nilai default-nya adalah "Before" atau "After" sesuai posisinya.

Loading dan Error menjelaskan status pemuatan yang dikelola aplikasi. Loading lebih diprioritaskan daripada Bitmap; Error yang tidak kosong lebih diprioritaskan daripada keduanya. Jika salah satu sisi belum siap, gambar yang tersedia ditampilkan secara utuh dan pemisah dinonaktifkan, alih-alih membandingkan gambar dengan placeholder.

### ImageFit

```go
type ImageFit string
```

ImageFit mengikuti CSS object-fit dengan object-position di tengah.

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

### ImageComparison

```go
type ImageComparison struct {
	// contains filtered or unexported fields
}
```

ImageComparison adalah perbandingan gambar yang dipertahankan dan dapat menerima fokus. Element memasangnya. Ubah melalui metode-metodenya pada goroutine UI.

Penunjuk: tekan atau seret di mana pun pada gambar untuk memindahkan pemisah. Penangkapan tetap dipertahankan saat penunjuk meninggalkan komponen dan berakhir ketika dilepas, dibatalkan, kehilangan fokus, atau dihapus. Papan ketik: fokuskan pemisah, lalu gunakan Left/Down, Right/Up, Home, atau End. Teknologi asistif menerima rentang serta tindakan penambahan/pengurangan yang sama seperti slider native.

Geometri diturunkan dari batas saat ini pada setiap peristiwa penggambaran dan input, sehingga posisi pembagian mengikuti perubahan ukuran tanpa koordinat yang disimpan dalam cache. ID slider yang dihasilkan adalah "\<id>::divider"; label sisi digambar, bukan dibuat sebagai widget terpisah.

#### Metode

```go
func (c *ImageComparison) Position() float64
```

Position mengembalikan persentase Before saat ini dalam rentang \[0, 100].

```go
func (c *ImageComparison) Root() *Widget
```

Root mengembalikan grup perbandingan yang dipertahankan.

```go
func (c *ImageComparison) SetImages(before, after ImageComparisonImage)
```

SetImages mengganti kedua sumber beserta status pemuatan atau kegagalannya. Pasangan yang siap akan mengaktifkan kembali pemisah. Meneruskan sumber dengan bitmap nil, Loading yang disetel, atau Error yang disetel akan mempertahankan tampilan perbandingan dalam keadaan tidak tersedia.

```go
func (c *ImageComparison) SetPosition(position float64) bool
```

SetPosition memindahkan pemisah, menyesuaikannya ke Step dan membatasinya ke \[0, 100]. Metode ini melaporkan apakah posisi berubah dan memanggil OnChange pada goroutine UI.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImageComparison` dengan salah satu nama di atas.
