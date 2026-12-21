---
title: "Laci"
description: "Laci adalah lembar yang muncul dari tepi bawah dan berpindah secara pas di antara beberapa ukuran. Pengguna dapat menyeret gagangnya atau menggunakan tombol panah saat gagang tersebut difokuskan untuk mempertinggi atau memperpendeknya."
slug: "experimental/fluidui/reference/components/drawer"
sourcePath: "experimental/fluidui/reference/components/drawer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/drawer-dark.webp?theme=dark" alt="Laci terbuka di bagian bawah jendela dengan gagang seret, judul Sasaran gerak harian, deskripsi, penggeser, dan tombol Selesai, di atas jendela yang diredupkan, dengan tooltip kecil di atas gagang" width="840" height="380">
<img src="/assets/fluidui/reference/drawer-light.webp?theme=light" alt="Laci terbuka di bagian bawah jendela dengan gagang seret, judul Sasaran gerak harian, deskripsi, penggeser, dan tombol Selesai, di atas jendela yang diredupkan, dengan tooltip kecil di atas gagang" width="840" height="380">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di bagian mana pun dalam pohon jendela yang menerima nilai tersebut.

```go
func drawerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Set daily goal", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "goal"}).ID("open"),
		// A drawer rises from the bottom and snaps to the sizes in SnapPoints; drag its handle or use the arrow keys.
		fluidui.NewDrawer(fluidui.DrawerOptions{
			Title:       "Daily move goal",
			Description: "Set how many calories you want to burn each day.",
			SnapPoints:  []float64{.6, .9},
			Content: []fluidui.Element{
				fluidui.NewSlider(fluidui.SliderProps{Value: 350, Min: 100, Max: 800}),
			},
			Footer: []fluidui.Element{fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "goal"})},
		}).ID("goal"))
}
```

## API

### NewDrawer

```go
func NewDrawer(options DrawerOptions) Element
```

NewDrawer adalah lembar yang berpindah secara pas di antara beberapa ukuran dan dapat diseret melalui gagangnya. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*Drawer miliknya.

### DrawerOptions

```go
type DrawerOptions struct {
	ID, Parent, Title, Description string
	Side                           SheetSide
	SnapPoints                     []float64
	InitialSnap                    int
	Open                           bool
	Content, Footer                []Element
	AnimationDuration              time.Duration
	OnEvent                        func(Event)
	OnOpenChange                   func(bool)
	OnSnapChange                   func(DrawerSnap)
}
```

DrawerOptions menyusun Sheet modal dengan gagang seret yang dapat diakses menggunakan papan ketik, Content yang dapat digulir secara terpisah, dan Footer tetap. Nilai default Side adalah bottom. SnapPoints adalah pecahan yang berurutan membesar dari sumbu viewport yang relevan dalam rentang (0,1]; jika titik dihilangkan, nilai defaultnya adalah 50% dan 85%. InitialSnap adalah indeks berbasis nol. AnimationDuration secara opsional memperhalus perpindahan antartitik snap menggunakan clock milik UI.Update; nilai nol langsung menerapkan perubahan. Operasi buka/tutup menggunakan siklus hidup modal yang sudah ada.

### Drawer

```go
type Drawer struct {
	HandleID, ContentID, BodyID, FooterID string
	// contains filtered or unexported fields
}
```

Drawer adalah pengontrol Sheet yang dipertahankan. Root dapat menjadi Trigger atau CloseTarget milik tombol biasa. Penyeretan dibatasi pada HandleID, sehingga menggulir dan mengedit konten tidak akan pernah memulai gestur laci.

### UI.AddDrawer

```go
func (ui *UI) AddDrawer(options DrawerOptions) (*Drawer, error)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay menampilkan dialog atau popover, memancarkan OpenChange, dan memfokuskan elemen anak aktif pertamanya. Saat ditutup, fokus sebelumnya dipulihkan. Dialog membatasi fokus papan ketik agar tetap berada di dalamnya.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDrawer` dengan salah satu nama di atas.
