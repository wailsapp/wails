---
title: "Input tag"
description: "Input tag menyimpan daftar tag pendek. Tombol Enter atau koma menambahkan tag, tombol Backspace atau tombol hapus menghapus tag, dan validator dapat menolak tag dengan menampilkan pesan."
slug: "experimental/fluidui/reference/components/tag-input"
sourcePath: "experimental/fluidui/reference/components/tag-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tag-input-dark.webp?theme=dark" alt="Kolom Topik dengan deskripsi di bawah labelnya dan tiga tag, go, gpu, dan desktop, masing-masing dilengkapi tombol hapus, lalu diikuti kotak kosong untuk menambahkan tag lain" width="588" height="106">
<img src="/assets/fluidui/reference/tag-input-light.webp?theme=light" alt="Kolom Topik dengan deskripsi di bawah labelnya dan tiga tag, go, gpu, dan desktop, masing-masing dilengkapi tombol hapus, lalu diikuti kotak kosong untuk menambahkan tag lain" width="588" height="106">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima objek tersebut.

```go
func tagInputExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewTagInput(fluidui.TagInputOptions{
			Label:       "Topics",
			Description: "Press Enter or comma to add a tag.",
			Placeholder: "Add a topic",
			Tags:        []string{"go", "gpu", "desktop"},
			MaxTags:     6,
			Validate: func(tag string) error {
				if len(tag) < 2 {
					return fmt.Errorf("tags need at least two characters")
				}
				return nil
			},
		}))
}
```

## API

### NewTagInput

```go
func NewTagInput(options TagInputOptions) Element
```

NewTagInput mengedit daftar nilai pendek yang ditampilkan sebagai chip. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*TagInput miliknya.

### TagInputOptions

```go
type TagInputOptions struct {
	ID, Parent      string
	Tags            []string
	Separators      []rune
	Placeholder     string
	Label           string
	Description     string
	MaxTags         int
	AllowDuplicates bool
	Disabled        bool
	Invalid         bool
	Validate        func(string) error
	OnChange        func(TagInputState)
	Flex            *FlexStyle
}
```

TagInputOptions mengonfigurasi kontrol teks bertoken. Tag merupakan nilai, bukan widget turunan, sehingga aplikasi menentukan maknanya. Tombol Enter dan setiap pemisah yang dikonfigurasi mengonfirmasi draf; draf juga dikonfirmasi saat kolom ditinggalkan.

Separators secara default menggunakan koma jika nil. Slice kosong yang bukan nil hanya mengizinkan Enter untuk mengonfirmasi. Validate dijalankan setelah pemeriksaan pemangkasan spasi, duplikat, dan MaxTags. Perbandingan duplikat mengabaikan kapitalisasi kecuali AllowDuplicates ditetapkan. Semua metode dan callback harus dijalankan pada goroutine pembaruan UI.

### TagInput

```go
type TagInput struct {
	// contains filtered or unexported fields
}
```

TagInput adalah kolom tag yang dipertahankan. Tombol chip-nya menghapus tag ketika diaktifkan melalui penunjuk atau papan ketik; input draf tetap mendukung pengeditan teks biasa.

#### Metode

```go
func (t *TagInput) AddTag(value string) error
```

AddTag memvalidasi dan menambahkan tag. Nilai yang tidak valid disimpan di Errors dan dilaporkan melalui OnChange; nilai tersebut tidak pernah menggantikan tag saat ini.

```go
func (t *TagInput) Error() error
```

Error mengembalikan kesalahan validasi terbaru, atau nil.

```go
func (t *TagInput) Errors() []TagInputError
```

Errors mengembalikan salinan kesalahan validasi saat ini.

```go
func (t *TagInput) RemoveTag(value string) bool
```

RemoveTag menghapus tag pertama yang sama persis dan melaporkan apakah tag tersebut ada.

```go
func (t *TagInput) Root() *Widget
```

Root mengembalikan widget akar yang dipertahankan.

```go
func (t *TagInput) SetTags(tags []string) error
```

SetTags mengganti tag yang diterima setelah validasi. Metode ini hanya memancarkan OnChange jika slice benar-benar berubah.

```go
func (t *TagInput) Tags() []string
```

Tags mengembalikan salinan tag yang diterima sesuai urutan tampilannya.

### UI.AddTagInput

```go
func (ui *UI) AddTagInput(options TagInputOptions) (*TagInput, error)
```

AddTagInput memasang input tag dan mengembalikan pengontrolnya. Parent dan Flex menempatkan akar; kolomnya sendiri bertambah besar saat chip membungkus ke baris tambahan.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTagInput` dengan salah satu nama di atas.
