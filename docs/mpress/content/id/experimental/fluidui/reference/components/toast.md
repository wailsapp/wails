---
title: "Toast"
description: "Toast adalah pesan singkat yang muncul di sudut jendela, lalu menghilang dengan sendirinya. Tempatkan NewToaster di jendela, lalu tambahkan toast ke dalamnya dari kode Anda, dengan tindakan opsional seperti Undo."
slug: "experimental/fluidui/reference/components/toast"
sourcePath: "experimental/fluidui/reference/components/toast.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toast-dark.webp?theme=dark" alt="Jendela dengan tombol Simpan dan Gagal serta, di sudut kanan bawahnya, dua kartu toast: Perubahan disimpan dengan tombol Urungkan dan Tutup, serta Tidak dapat menyimpan berwarna merah" width="554" height="383">
<img src="/assets/fluidui/reference/toast-light.webp?theme=light" alt="Jendela dengan tombol Simpan dan Gagal serta, di sudut kanan bawahnya, dua kartu toast: Perubahan disimpan dengan tombol Urungkan dan Tutup, serta Tidak dapat menyimpan berwarna merah" width="554" height="383">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada pohon jendela yang menerima nilai tersebut.

```go
func toastExample() fluidui.Element {
	var toaster *fluidui.Toaster
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
		fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
			_, _ = toaster.Add(fluidui.ToastOptions{Title: "Changes saved", Description: "Your profile was updated.",
				ActionLabel: "Undo", OnAction: func() {}})
		}}).ID("saved"),
		fluidui.NewButton("Fail", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: func() {
			_, _ = toaster.Add(fluidui.ToastOptions{Title: "Could not save", Description: "The server did not answer.", Variant: fluidui.Destructive})
		}}).ID("failed"),
		// Put the toaster last in the window's root, so toasts draw above everything else.
		fluidui.NewToaster(fluidui.ToasterOptions{Position: fluidui.ToastBottomRight}).ID("toaster").Into(&toaster))
}
```

## API

### NewToaster

```go
func NewToaster(options ToasterOptions) Element
```

NewToaster menampilkan notifikasi di sudut jendela. Tempatkan langsung di root sebagai elemen terakhir agar toast digambar di atas elemen saudaranya; elemen ini tidak menggunakan ruang di sana. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*Toaster miliknya, lalu panggil Add.

### ToasterOptions

```go
type ToasterOptions struct {
	ID         string
	Position   ToastPosition
	MaxVisible int
}
```

### Toaster

```go
type Toaster struct {
	// contains filtered or unexported fields
}
```

#### Metode

```go
func (t *Toaster) Add(options ToastOptions) (string, error)
```

Add mengantrekan notifikasi nyata dan mengembalikan ID stabilnya. Batas waktu dijeda saat penunjuk berada di atas notifikasi atau notifikasi menerima fokus papan ketik. Masa aktif entri yang mengantre hanya berjalan saat entri terlihat.

```go
func (t *Toaster) Dismiss(id string) error
```

```go
func (t *Toaster) KeepFootClear(height float64)
```

KeepFootClear menjaga toast di sudut bawah pada jarak ini di atas bagian bawah jendela untuk mengakomodasi bilah yang ditempatkan aplikasi di sana. Nilai nol mengembalikan ruang bagian bawah tersebut.

```go
func (t *Toaster) Root() *Widget
```

```go
func (t *Toaster) State() []ToastState
```


### ToastOptions

```go
type ToastOptions struct {
	ID, Title, Description string
	Variant                Variant
	Duration               time.Duration
	Persistent             bool
	ActionLabel            string
	OnAction               func()
	OnDismiss              func()
}
```

### ToastPosition

```go
type ToastPosition string
```

```go
const (
	ToastBottomRight ToastPosition = ""
	ToastBottomLeft  ToastPosition = "bottom-left"
	ToastTopRight    ToastPosition = "top-right"
	ToastTopLeft     ToastPosition = "top-left"
)
```

### UI.AddToaster

```go
func (ui *UI) AddToaster(options ToasterOptions) (*Toaster, error)
```

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToaster` dengan salah satu nama di atas.
