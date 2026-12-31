---
title: "Lembar"
description: "Lembar adalah panel yang bergeser masuk dari salah satu tepi jendela untuk tugas sekunder, seperti pengaturan, sementara halaman tetap berada di belakangnya. Panel ini bersifat modal dan ditutup dengan Escape, tombol tutupnya, atau klik di luar panel."
slug: "experimental/fluidui/reference/components/sheet"
sourcePath: "experimental/fluidui/reference/components/sheet.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sheet-dark.webp?theme=dark" alt="Lembar terbuka di tepi kanan berjudul Pengaturan, berisi deskripsi, input nama tampilan, sakelar Notifikasi email yang aktif, dan tombol Simpan perubahan, di atas jendela yang diredupkan" width="475" height="475">
<img src="/assets/fluidui/reference/sheet-light.webp?theme=light" alt="Lembar terbuka di tepi kanan berjudul Pengaturan, berisi deskripsi, input nama tampilan, sakelar Notifikasi email yang aktif, dan tombol Simpan perubahan, di atas jendela yang diredupkan" width="475" height="475">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pada pohon jendela yang menerima nilai tersebut.

```go
func sheetExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open settings", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "settings"}).ID("open"),
		// The children stack under the title and scroll if they need to; a last
		// row of buttons stays at the foot.
		fluidui.NewSheet(fluidui.SheetProps{
			Title:       "Settings",
			Description: "Change how the app looks and behaves.",
			Options:     fluidui.SheetOptions{Side: fluidui.SheetRight, Extent: 320},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Display name"}),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
				fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify"),
				fluidui.NewText("Email notifications", fluidui.TextProps{})),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Save changes", fluidui.ButtonProps{CloseTarget: "settings"}).ID("save"))).ID("settings"))
}
```

## API

### NewSheet

```go
func NewSheet(props SheetProps, children ...Element) Element
```

NewSheet adalah panel yang bergeser masuk dari tepi jendela. Child biasa ditumpuk di bawah judul dan deskripsi dengan jarak 16px, lalu dapat digulir jika tingginya melebihi ruang yang tersedia; child terakhir yang berupa baris tombol, atau child yang ditentukan oleh FooterID, menjadi footer di bagian bawahnya. Tetapkan area gulir sebagai Options.ContentID untuk mengatur konten sendiri, atau tempatkan child menggunakan Bounds untuk memosisikannya secara tepat.

### SheetProps

```go
type SheetProps struct {
	Title, Description string
	Options            SheetOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### SheetOptions

```go
type SheetOptions struct {
	Side     SheetSide
	Extent   float64
	FooterID string
	// ContentID names a direct ScrollArea child that the sheet gives the room under
	// its header and above its footer. What it holds is laid out across the sheet,
	// and scrolls when it is taller than that room.
	ContentID string
	// StayOpen ignores presses outside the sheet. Escape still closes it.
	StayOpen bool
}
```

SheetOptions mengontrol panel modal yang ditambatkan ke viewport. Nilai default Side adalah kanan. Extent adalah lebar opsional (kiri/kanan) atau tinggi opsional (atas/bawah); nilai nol menggunakan lebar sisi responsif shadcn atau tinggi konten lembar horizontal. FooterID secara opsional menentukan child langsung berjenis FlexKind. Child-nya disusun secara vertikal dengan jarak 8px dan footer tetap berjarak 16px dari tepi lembar. Text dan Content menyediakan judul dan deskripsi; abaikan keduanya untuk menggunakan child header kustom. Koordinat child biasa dimulai di dalam satu-satunya bingkai.

### SheetSide

```go
type SheetSide string
```

SheetSide adalah tepi viewport tempat lembar ditambatkan.

```go
const (
	SheetRight  SheetSide = "right"
	SheetLeft   SheetSide = "left"
	SheetTop    SheetSide = "top"
	SheetBottom SheetSide = "bottom"
)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay menampilkan dialog atau popover, memancarkan OpenChange, dan memfokuskan child aktif pertama. Saat ditutup, fokus sebelumnya dipulihkan. Dialog menahan fokus keyboard di dalamnya.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay menutup overlay beserta overlay/select bertingkat di dalamnya tanpa mengaktifkan kontrol yang berada di bawahnya.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSheet` dengan salah satu nama di atas.
