---
title: "Dialog peringatan"
description: "Dialog peringatan meminta pengguna mengonfirmasi tindakan yang tidak dapat dibatalkan. Dialog ini bersifat modal, mengabaikan klik di luar dialog, dan, jika CancelID menentukan tombol Batal, memindahkan fokus ke tombol tersebut agar tombol Enter tidak pernah mengonfirmasi secara tidak sengaja."
slug: "experimental/fluidui/reference/components/alert-dialog"
sourcePath: "experimental/fluidui/reference/components/alert-dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark" alt="Dialog peringatan terbuka yang menanyakan Hapus proyek ini?, disertai peringatan bahwa tindakan ini tidak dapat dibatalkan serta tombol Batal dan Hapus, di atas jendela yang diredupkan dengan tombol Hapus proyek" width="840" height="324">
<img src="/assets/fluidui/reference/alert-dialog-light.webp?theme=light" alt="Dialog peringatan terbuka yang menanyakan Hapus proyek ini?, disertai peringatan bahwa tindakan ini tidak dapat dibatalkan serta tombol Batal dan Hapus, di atas jendela yang diredupkan dengan tombol Hapus proyek" width="840" height="324">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon jendela menerima nilai tersebut.

```go
func alertDialogExample() fluidui.Element {
	status := fluidui.NewText("Project kept", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Delete project", fluidui.ButtonProps{Variant: fluidui.Destructive, Trigger: "confirm"}),
		status,
		// Cancel gets the focus first, so Enter never confirms by accident.
		fluidui.NewAlertDialog(fluidui.AlertDialogProps{
			Title:       "Delete this project?",
			Description: "This removes all 14 files and cannot be undone.",
			Options:     fluidui.AlertDialogOptions{CancelID: "cancel", FooterID: "confirm-footer"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Cancel", fluidui.ButtonProps{Variant: fluidui.Outline, CloseTarget: "confirm"}).ID("cancel"),
				fluidui.NewButton("Delete", fluidui.ButtonProps{Variant: fluidui.Destructive, CloseTarget: "confirm",
					OnClick: func() { status.Widget.Text = "Project deleted" }})).ID("confirm-footer")).ID("confirm"))
}
```

## API

### NewAlertDialog

```go
func NewAlertDialog(props AlertDialogProps, children ...Element) Element
```

NewAlertDialog adalah dialog konfirmasi yang terdiri dari judul, deskripsi, dan tombol. Tanpa FooterID, satu-satunya baris menjadi footer; demikian pula baris terakhir yang berisi tombol, sedangkan tombol tanpa baris akan diberi baris. Lihat AlertDialog.

### AlertDialogProps

```go
type AlertDialogProps struct {
	Title, Description string
	Options            AlertDialogOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### AlertDialogOptions

```go
type AlertDialogOptions struct {
	Small    bool
	CancelID string
	FooterID string
}
```

AlertDialogOptions mengonfigurasi modal konfirmasi. CancelID mengidentifikasi elemen turunan aktif yang menerima fokus awal, tanpa bergantung pada urutan penyisipan. Jika kontrol batal tidak tersedia, modal itu sendiri menerima fokus. Tombol dapat menggunakan CloseTarget untuk menutup modal. Penekanan penunjuk di luar modal tidak pernah menutupnya. FooterID secara opsional menentukan nama elemen turunan langsung berjenis FlexKind; susunan responsifnya sama dengan AlertDialogFooter. Small menggunakan varian ringkas shadcn berukuran 320px yang diposisikan di tengah.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay menampilkan dialog atau popover, memancarkan OpenChange, dan memfokuskan elemen turunan aktif pertamanya. Saat ditutup, fokus sebelumnya dipulihkan. Dialog menahan fokus papan ketik di dalamnya.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay menutup overlay beserta semua overlay atau pilihan bertingkat di dalamnya tanpa mengaktifkan kontrol di bawahnya.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlertDialog` dengan salah satu nama di atas.
