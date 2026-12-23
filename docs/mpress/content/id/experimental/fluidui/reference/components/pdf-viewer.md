---
title: "Penampil PDF"
description: "Penampil PDF menampilkan halaman dokumen PDF dengan kontrol halaman dan pembesaran. Penampil ini membuka data byte yang sudah berada di memori atau file pada disk, dengan atau tanpa kata sandi."
slug: "experimental/fluidui/reference/components/pdf-viewer"
sourcePath: "experimental/fluidui/reference/components/pdf-viewer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark" alt="Penampil PDF dengan bilah alat berisi panah halaman, kotak halaman, dan tombol pembesaran, kolom gambar mini halaman di sebelah kiri, serta sampul brosur This is Wales di sampingnya, yang menampilkan kota pelabuhan dengan rumah-rumah berwarna di bawah menara gereja" width="796" height="606">
<img src="/assets/fluidui/reference/pdf-viewer-light.webp?theme=light" alt="Penampil PDF dengan bilah alat berisi panah halaman, kotak halaman, dan tombol pembesaran, kolom gambar mini halaman di sebelah kiri, serta sampul brosur This is Wales di sampingnya, yang menampilkan kota pelabuhan dengan rumah-rumah berwarna di bawah menara gereja" width="796" height="606">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun dalam pohon jendela yang menerima nilai tersebut.

```go
// samplePDF is the document the PDF viewer example opens: Visit Wales's This is Wales. Here the
// gallery embeds the one copy of the file; in your own program, embed yours with
// //go:embed sample.pdf over a []byte variable.
var samplePDF = components.SamplePDF()

func pdfViewerExample() fluidui.Element {
	// samplePDF holds the file's bytes, from go:embed or os.ReadFile. To open a
	// file by path use NewPDFViewerFromFile, and for a protected one the
	// WithPassword variants.
	viewer, err := fluidui.NewPDFViewerFromBytes("manual", samplePDF, fluidui.PDFViewerProps{
		Label:    "Sample document",
		FitWidth: true,
	})
	if err != nil {
		return fluidui.NewText("Cannot open the document: "+err.Error(), fluidui.TextProps{})
	}
	return viewer.Element.WithHeight(fluidui.Px(420))
}
```

## API

### NewPDFViewerFromBytes

```go
func NewPDFViewerFromBytes(id string, data []byte, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromBytes adalah padanan dalam memori dari NewPDFViewerFromFile.

### NewPDFViewerFromBytesWithPassword

```go
func NewPDFViewerFromBytesWithPassword(id string, data []byte, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromBytesWithPassword adalah padanan dalam memori terenkripsi dari NewPDFViewerFromFileWithPassword.

### NewPDFViewerFromFile

```go
func NewPDFViewerFromFile(id, path string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewer membuat penampil, tetapi tidak menambahkannya ke UI. Tambahkan Element satu kali dengan UI.AddTree dan panggil Layout sebelum berinteraksi. Provider nil merupakan status kosong yang valid; status ini melaporkan pesan konfigurasi alih-alih menyebabkan panic. NewPDFViewerFromFile membuka PDF yang sebenarnya menggunakan pembaca native dalam repositori dan mengembalikan penampil yang didukung olehnya. Dokumen diurai satu kali; rasterisasi halaman tetap berjalan secara asinkron melalui worker milik penampil. Setelah file dibuka, penampil tidak mengambil alih kepemilikannya.

### NewPDFViewerFromFileWithPassword

```go
func NewPDFViewerFromFileWithPassword(id, path, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromFileWithPassword adalah NewPDFViewerFromFile dengan kata sandi untuk dokumen yang dilindungi Standard Security Handler. Kesalahan kata sandi dikembalikan sebagai pdf.ErrPasswordRequired (untuk Open) atau pdf.ErrInvalidPassword.

### NewPDFViewer

```go
func NewPDFViewer(id string, props PDFViewerProps) *PDFViewer
```

### PDFViewerProps

```go
type PDFViewerProps struct {
	Provider     PDFPageProvider
	Page         int
	Zoom         float64
	Label        string
	FitWidth     bool
	OnPageChange func(page int)
	OnError      func(error)
}
```

PDFViewerProps mengonfigurasi penampil halaman yang didukung provider. Page adalah indeks halaman awal berbasis nol. Zoom adalah pengali; 1 berarti 72 DPI, sedangkan nilai nol menggunakan nilai default 1. FitWidth dimulai dalam mode penyesuaian terhadap lebar setelah layout menyediakan viewport. Callback menerima indeks halaman berbasis nol dan tidak pernah dijalankan oleh setter terprogram.

### PDFPageProvider

```go
type PDFPageProvider interface {
	PageCount() int
	PageSize(page int) (width, height float64, err error)
	RenderPage(page int, dpi float64) (image.Image, error)
}
```

PDFPageProvider menyediakan geometri halaman dan konten halaman raster. RenderPage mungkin berjalan lambat; penampil memanggilnya dari goroutine worker dan menerbitkan hasilnya melalui Poll. Implementasi harus aman terhadap sejumlah kecil pemanggilan render serentak oleh penampil dan tidak boleh mengubah status UI.

Ini sengaja dirancang sebagai abstraksi provider halaman native. Renderer ASMR/HTML dapat merender elemen antarmuka HTML, tetapi tidak dapat merender konten halaman PDF, sehingga penampil tidak meneruskan halaman melaluinya. Host yang menginginkan pratinjau HTML dapat menyematkan penampil ini di samping permukaan ASMR, tetapi bitmap halaman dan lapisan teks tetap berada di sini.

### PDFViewer

```go
type PDFViewer struct {
	Element Element
	// contains filtered or unexported fields
}
```

PDFViewer adalah penampil dokumen multihalaman dengan bilah alat, panel halaman, dan area halaman yang dapat digulir. Halaman yang telah dirender disimpan dalam cache sebagai Bitmap dan digambar dengan Renderer.DrawBitmap. Gunakan Poll (atau loop pembaruan host yang memanggilnya) untuk mengirimkan hasil render yang telah selesai; goroutine UI tidak pernah terblokir oleh provider.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPDFViewerFromBytes` dengan salah satu nama di atas.
